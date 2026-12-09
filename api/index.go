package handler

import (
	"net/http"

	"github.com/philopaterwaheed/passGO/pkg/vercel"
)

// Handler is the Vercel serverless entrypoint for the PassGO API.
func Handler(w http.ResponseWriter, r *http.Request) {
	vercel.Handler(w, r)
}
