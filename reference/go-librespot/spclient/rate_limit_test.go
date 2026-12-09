//go:build test_unit

package spclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	librespot "github.com/devgianlu/go-librespot"
	streamingpb "github.com/devgianlu/go-librespot/proto/spotify/streaming"
)

func statusTestClient(t *testing.T, handler http.HandlerFunc) (*Spclient, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	base, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatalf("failed parsing base url: %v", err)
	}
	return &Spclient{
		log:         &librespot.NullLogger{},
		client:      server.Client(),
		baseUrl:     base,
		accessToken: func(context.Context, bool) (string, error) { return "token", nil },
	}, &calls
}

func TestRateLimitWindowHandsResponseToCaller(t *testing.T) {
	previous := rateLimitRetryWindow
	rateLimitRetryWindow = 100 * time.Millisecond
	t.Cleanup(func() { rateLimitRetryWindow = previous })

	sp, calls := statusTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	resp, err := sp.Request(context.Background(), http.MethodGet, "/x", nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", resp.StatusCode)
	}
	if calls.Load() < 2 {
		t.Fatalf("calls = %d, want at least one retry", calls.Load())
	}
}

func TestRateLimitRecoversBeforeWindow(t *testing.T) {
	var attempts atomic.Int32
	sp, _ := statusTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	resp, err := sp.Request(context.Background(), http.MethodGet, "/x", nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || attempts.Load() != 2 {
		t.Fatalf("status = %d, calls = %d, want 200 after one retry", resp.StatusCode, attempts.Load())
	}
}

func TestPlayPlayReturnsStatusError(t *testing.T) {
	previous := rateLimitRetryWindow
	rateLimitRetryWindow = 50 * time.Millisecond
	t.Cleanup(func() { rateLimitRetryWindow = previous })

	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests} {
		sp, _ := statusTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		})
		_, err := sp.PlayPlayRequest(context.Background(), []byte{1}, &streamingpb.PlayPlayLicenseRequest{})
		var statusErr *PlayPlayStatusError
		if !errors.As(err, &statusErr) || statusErr.StatusCode != status {
			t.Fatalf("error = %v, want PlayPlayStatusError with status %d", err, status)
		}
	}
}
