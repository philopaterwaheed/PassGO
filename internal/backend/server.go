package backend

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/philopaterwaheed/passGO/internal/backend/config"
	"github.com/philopaterwaheed/passGO/internal/backend/database"
	"github.com/philopaterwaheed/passGO/internal/backend/handlers"
	"github.com/philopaterwaheed/passGO/internal/backend/middleware"
)

var (
	handlerMu sync.Mutex
	handler   http.Handler
)

// Handler returns the initialized HTTP handler, connecting to MongoDB on first use.
// It is safe to call on every request; a failed initialization is retried on the next call.
func Handler() (http.Handler, error) {
	handlerMu.Lock()
	defer handlerMu.Unlock()

	if handler != nil {
		return handler, nil
	}

	if err := database.Connect(config.MongoURI, config.MongoDatabase); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	userRepo := database.NewUserRepository()
	if err := userRepo.CreateIndexes(ctx); err != nil {
		log.Printf("Warning: Failed to create indexes: %v", err)
	} else {
		log.Println("Database indexes created successfully")
	}

	handler = SetupRouter()
	return handler, nil
}

// Run starts the Gin HTTP server
func Run() {
	h, err := Handler()
	if err != nil {
		log.Fatalf("Failed to initialize backend: %v", err)
	}
	defer database.Disconnect()

	if err := http.ListenAndServe(":"+config.Port, h); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}

// SetupRouter configures and returns the Gin router
func SetupRouter() *gin.Engine {
	if config.Environment == "production" || os.Getenv("VERCEL") != "" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()
	if os.Getenv("VERCEL") != "" {
		router.TrustedPlatform = "X-Real-Ip"
	}

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = false
	corsConfig.AllowCredentials = true
	corsConfig.AllowOriginFunc = func(origin string) bool {
		return true
	}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept", "X-Master-Password"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	router.Use(cors.New(corsConfig))

	// API routes group
	api := router.Group("/api")
	rateLimiter, err := middleware.NewIPRateLimiter(middleware.RateLimitOptions{
		RedisURL:      config.RateLimitRedisURL,
		Requests:      config.RateLimitRequests,
		WindowSeconds: config.RateLimitWindowSeconds,
	})
	if err != nil {
		log.Printf("Warning: Rate limiter not initialized: %v", err)
	} else if rateLimiter != nil {
		api.Use(rateLimiter)
		log.Printf(
			"Rate limiter enabled: %d requests per %d seconds",
			config.RateLimitRequests,
			config.RateLimitWindowSeconds,
		)
	}
	{
		// Auth routes (public)
		authHandler, err := handlers.NewAuthHandler()
		if err != nil {
			log.Printf("Warning: Auth handler not initialized (Supabase not configured): %v", err)
		} else {
			auth := api.Group("/auth")
			{
				auth.POST("/signup", authHandler.Signup)
				auth.POST("/login", authHandler.Login)
				auth.GET("/verify-email", authHandler.VerifyEmail)
				auth.POST("/verify-hash", authHandler.VerifyHash)
				auth.POST("/resend-verification", authHandler.ResendVerification)
				auth.POST("/forgot-password", authHandler.ForgotPassword)
				auth.GET("/reset-password", authHandler.ResetPasswordPage)
				auth.POST("/update-password", authHandler.UpdatePassword)
				auth.POST("/refresh", authHandler.RefreshToken)

				// Protected auth routes
				auth.GET("/me", middleware.AuthMiddleware(), authHandler.GetCurrentUser)
				auth.PUT("/account-password", middleware.AuthMiddleware(), authHandler.UpdateAccountPassword)
			}
		}

		// Vault routes
		vaultHandler := handlers.NewVaultHandler()
		vaultsGroup := api.Group("/vaults")
		vaultsGroup.Use(middleware.AuthMiddleware())
		{
			vaultsGroup.POST("", vaultHandler.CreateVault)
			vaultsGroup.GET("", vaultHandler.GetVaults)
			vaultsGroup.PUT("/master-password", vaultHandler.UpdateMasterPassword)
			vaultsGroup.GET("/:id", vaultHandler.GetVault)
			vaultsGroup.PUT("/:id", vaultHandler.UpdateVault)
			vaultsGroup.DELETE("/:id", vaultHandler.DeleteVault)
		}
	}

	return router
}
