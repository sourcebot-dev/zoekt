package httpfetch

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCrossOriginRedirect(t *testing.T) {
	var contacted atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contacted.Store(true)
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusFound))
	defer redirect.Close()
	for _, archive := range []bool{true, false} {
		resp, err := get(redirect.URL, time.Second, archive)
		if err == nil {
			resp.Body.Close()
			t.Error("cross-origin redirect succeeded")
		}
	}
	if contacted.Load() {
		t.Fatal("request reached the redirect target")
	}
}

func TestArchiveRedirectPolicy(t *testing.T) {
	from := httptest.NewRequest("GET", "https://api.github.com/repos/org/repo/tarball", nil)
	via := []*http.Request{from}
	to := httptest.NewRequest("GET", "https://codeload.github.com/org/repo/tar.gz/main", nil)
	to.Header.Set("Authorization", "example")
	to.Header.Set("Cookie", "example")
	if err := redirectPolicy(false)(to, via); err == nil {
		t.Fatal("config accepted an archive redirect")
	}
	if err := redirectPolicy(true)(to, via); err != nil {
		t.Fatal(err)
	}
	if to.Header.Get("Authorization") != "" || to.Header.Get("Cookie") != "" {
		t.Fatal("archive redirect retained credentials")
	}
	downgrade := httptest.NewRequest("GET", "http://api.github.com/archive", nil)
	if err := redirectPolicy(true)(downgrade, via); err == nil {
		t.Fatal("accepted HTTPS downgrade")
	}
}
