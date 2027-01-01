package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/devgianlu/go-librespot/spclient"
)

func TestRateLimitCooldownGrowsAndIsCapped(t *testing.T) {
	first := rateLimitCooldown(1, 0)
	if first < 54*time.Second || first > 66*time.Second {
		t.Fatalf("round 1 cooldown = %v, want about one minute", first)
	}
	third := rateLimitCooldown(3, 0)
	if third < 216*time.Second || third > 264*time.Second {
		t.Fatalf("round 3 cooldown = %v, want about four minutes", third)
	}
	capped := rateLimitCooldown(9, 0)
	if capped < 9*time.Minute || capped > 11*time.Minute {
		t.Fatalf("round 9 cooldown = %v, want about ten minutes", capped)
	}
}

func TestRateLimitCooldownHonoursRetryAfter(t *testing.T) {
	got := rateLimitCooldown(1, 5*time.Minute)
	if got < 270*time.Second || got > 330*time.Second {
		t.Fatalf("cooldown = %v, want about five minutes", got)
	}
	capped := rateLimitCooldown(1, time.Hour)
	if capped < 810*time.Second || capped > 990*time.Second {
		t.Fatalf("cooldown = %v, want about fifteen minutes", capped)
	}
}

func TestThrottleGateWaitsAfterTrip(t *testing.T) {
	gate := &throttleGate{}
	if err := gate.wait(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	gate.trip(60 * time.Millisecond)
	start := time.Now()
	if err := gate.wait(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Fatalf("waited %v, want at least the tripped delay", elapsed)
	}
}

func TestThrottleGateKeepsTheLongestDelay(t *testing.T) {
	gate := &throttleGate{}
	gate.trip(time.Hour)
	gate.trip(time.Millisecond)
	gate.mu.Lock()
	until := gate.until
	gate.mu.Unlock()
	if remaining := time.Until(until); remaining < 30*time.Minute {
		t.Fatalf("remaining = %v, want the longer delay to win", remaining)
	}
}

func TestThrottleGateStopsWithContext(t *testing.T) {
	gate := &throttleGate{}
	gate.trip(time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := gate.wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestRateLimitDelayReadsRetryAfter(t *testing.T) {
	err := fmt.Errorf("%w: %w", errRateLimited, &spclient.PlayPlayStatusError{StatusCode: http.StatusTooManyRequests, RetryAfter: 33 * time.Second})
	if got := rateLimitDelay(err); got != 33*time.Second {
		t.Fatalf("delay = %v, want 33s", got)
	}
	if got := rateLimitDelay(errors.New("network down")); got != 0 {
		t.Fatalf("delay = %v, want 0", got)
	}
}

func TestLicenseRetryable(t *testing.T) {
	if !licenseRetryable(errors.New("network down")) {
		t.Fatal("network errors must be retried")
	}
	if !licenseRetryable(licenseStatusError(http.StatusServiceUnavailable)) {
		t.Fatal("transient server statuses must be retried")
	}
	if licenseRetryable(licenseStatusError(http.StatusForbidden)) {
		t.Fatal("a refused license must not be retried")
	}
	if licenseRetryable(licenseStatusError(http.StatusTooManyRequests)) {
		t.Fatal("a rate limit must be left to the batch")
	}
}
