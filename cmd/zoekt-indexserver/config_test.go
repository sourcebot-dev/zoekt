package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRemoteMirrorConfig(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"GithubOrg":"example"}]`))
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/config", http.StatusFound)
	})
	mux.HandleFunc("/failure", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("[]"))
	})
	mux.HandleFunc("/large", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("[]"))
		padding := make([]byte, 1<<16)
		for i := range padding {
			padding[i] = ' '
		}
		for range 256 {
			if _, err := w.Write(padding); err != nil {
				return
			}
		}
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	cfg, err := readConfigURL(server.URL + "/redirect")
	if err != nil || len(cfg) != 1 || cfg[0].GithubOrg != "example" {
		t.Fatalf("reading redirected config: %v, %v", cfg, err)
	}
	for _, path := range []string{"/failure", "/large"} {
		if _, err := readConfigURL(server.URL + path); err == nil {
			t.Errorf("accepted invalid response from %s", path)
		}
	}
}
