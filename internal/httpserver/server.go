// Package httpserver provides shared defaults for Zoekt HTTP listeners.
package httpserver

import (
	"net/http"
	"time"
)

// New bounds header reads and idle keep-alives. Indexing jobs and streaming
// searches can run for much longer, so handlers own their operation deadlines.
func New(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}
