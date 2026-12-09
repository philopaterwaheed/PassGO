package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var (
	client   *mongo.Client
	database *mongo.Database
)

// Connect establishes a connection to MongoDB
func Connect(uri, dbName string) error {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().
		ApplyURI(uri).
		SetServerAPIOptions(serverAPI).
		SetServerSelectionTimeout(10 * time.Second).
		SetMaxConnIdleTime(60 * time.Second)
	if os.Getenv("VERCEL") != "" {
		// Each serverless instance handles one request at a time; a large pool per instance exhausts Atlas connection limits.
		opts.SetMaxPoolSize(5).SetMinPoolSize(0)
	}

	newClient, err := mongo.Connect(opts)
	if err != nil {
		return fmt.Errorf("connect to MongoDB: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := newClient.Ping(ctx, readpref.Primary()); err != nil {
		_ = newClient.Disconnect(context.Background())
		return fmt.Errorf("ping MongoDB: %w", err)
	}

	client = newClient
	database = client.Database(dbName)
	log.Println("Pinged your deployment. You successfully connected to MongoDB!")

	return nil
}

// Disconnect closes the MongoDB connection
func Disconnect() error {
	if client == nil {
		return nil
	}

	if err := client.Disconnect(context.TODO()); err != nil {
		return fmt.Errorf("disconnect from MongoDB: %w", err)
	}

	log.Println("Successfully disconnected from MongoDB")
	return nil
}

// GetDatabase returns the database instance
func GetDatabase() *mongo.Database {
	return database
}

// GetClient returns the MongoDB client instance
func GetClient() *mongo.Client {
	return client
}

// GetCollection returns a collection from the database
func GetCollection(collectionName string) *mongo.Collection {
	if database == nil {
		log.Fatal("Database not initialized. Call Connect() first.")
	}
	return database.Collection(collectionName)
}
