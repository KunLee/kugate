// Package mockprovider simulates a third-party API for exercising KuGate locally.
package mockprovider

import (
	"log"
	"net/http"
)

// New returns the provider's HTTP handler. Requests are logged to logger.
//
// Lab 00: replace this stub until `go test ./internal/mockprovider` passes.
func New(logger *log.Logger) http.Handler {
	mux := http.NewServeMux()
	// TODO: GET /health
	// TODO: GET /api/orders
	// TODO: GET /api/orders/{id}
	// TODO: log method, path and timestamp for every request
	return mux
}
