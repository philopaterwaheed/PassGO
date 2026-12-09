// Package vercel exposes the backend outside internal/: the Vercel Go builder
// compiles api/ as a separate module, which cannot import internal packages.
package vercel

import (
	"log"
	"net/http"

	"github.com/philopaterwaheed/passGO/internal/backend"
)

// Handler serves a single request through the PassGO API router.
func Handler(w http.ResponseWriter, r *http.Request) {
	h, err := backend.Handler()
	if err != nil {
		log.Printf("Failed to initialize backend: %v", err)
		http.Error(w, `{"error":"Service temporarily unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	h.ServeHTTP(w, r)
}
