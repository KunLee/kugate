package main

import "net/http"

func pace(next http.Handler) http.Handler {
	// Exercise: create one shared 200 ms ticker here, outside the closure.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Wait for a tick or request cancellation before forwarding.
		next.ServeHTTP(w, r)
	})
}
