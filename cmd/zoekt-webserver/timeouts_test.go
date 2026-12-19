package main

import (
	"net/http"
	"testing"
)

func TestWebServerTimeouts(t *testing.T) {
	mux := http.NewServeMux()
	srv := newWebServer(":6070", mux)
	if srv.Handler != mux || srv.Addr != ":6070" {
		t.Fatal("server lost its handler or address")
	}
	if srv.ReadHeaderTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Fatal("header and idle timeouts must be positive")
	}
	if srv.ReadTimeout != 0 || srv.WriteTimeout != 0 {
		t.Fatal("a server-wide deadline can interrupt streaming searches")
	}
}
