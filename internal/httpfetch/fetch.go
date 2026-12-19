// Package httpfetch handles downloads from operator-selected HTTP endpoints.
package httpfetch

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

// Config fetches an operator-selected mirror configuration.
func Config(rawURL string) (*http.Response, error) {
	return get(rawURL, 30*time.Second, false)
}

// Archive fetches an operator-selected archive, including GitHub tarballs.
func Archive(rawURL string) (*http.Response, error) {
	return get(rawURL, time.Hour, true)
}

// The operator can select private hosts.
// A redirect must stay on the selected origin unless it is GitHub's archive
// handoff. The timeout covers reading the response body as well.
func get(rawURL string, timeout time.Duration, archive bool) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if (req.URL.Scheme != "http" && req.URL.Scheme != "https") || req.URL.Hostname() == "" {
		return nil, errors.New("expected an absolute HTTP or HTTPS URL")
	}
	client := http.Client{
		Timeout:       timeout,
		CheckRedirect: redirectPolicy(archive),
	}
	return client.Do(req)
}

func redirectPolicy(archive bool) func(*http.Request, []*http.Request) error {
	return func(next *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		from, to := via[len(via)-1].URL, next.URL
		if from.Scheme == to.Scheme && strings.EqualFold(from.Host, to.Host) {
			return nil
		}
		if archive && from.Scheme == "https" && to.Scheme == "https" &&
			(from.Host == "api.github.com" || from.Host == "github.com") && to.Host == "codeload.github.com" && to.User == nil {
			next.Header.Del("Authorization")
			next.Header.Del("Cookie")
			return nil
		}
		return errors.New("redirect outside the configured origin")
	}
}
