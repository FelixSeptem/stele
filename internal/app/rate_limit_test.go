package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/FelixSeptem/stele/internal/auth"
	"golang.org/x/time/rate"
)

func TestWithRequestRateLimitRejectsBurstAndSetsRetryAfter(t *testing.T) {
	handler := withRequestRateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), 1, 1)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, rateLimitedRequest("primary-key"))
	if first.Code != http.StatusNoContent {
		t.Fatalf("first status = %d, want 204", first.Code)
	}

	second := httptest.NewRecorder()
	handler.ServeHTTP(second, rateLimitedRequest("primary-key"))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", second.Code)
	}
	if second.Header().Get("Retry-After") != "1" {
		t.Fatalf("Retry-After = %q, want 1", second.Header().Get("Retry-After"))
	}
	if strings.Contains(second.Body.String(), "primary-key") {
		t.Fatalf("rate limit body leaked credential: %s", second.Body.String())
	}

	other := httptest.NewRecorder()
	handler.ServeHTTP(other, rateLimitedRequest("secondary-key"))
	if other.Code != http.StatusNoContent {
		t.Fatalf("independent key status = %d, want 204", other.Code)
	}
}

func TestWithRequestRateLimitExemptsOperationalPaths(t *testing.T) {
	handler := withRequestRateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), 1, 1)

	for _, path := range []string{"/health", "/livez", "/ready", "/readyz", "/metrics"} {
		for i := 0; i < 3; i++ {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.RemoteAddr = "203.0.113.10:5000"
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				t.Fatalf("%s attempt %d status = %d, want exemption", path, i, rec.Code)
			}
		}
	}
}

func TestRateLimitClientKeyDoesNotRetainCredentials(t *testing.T) {
	req := rateLimitedRequest("super-secret-key")
	key := rateLimitClientKey(req)
	if !strings.HasPrefix(key, "key:") {
		t.Fatalf("key = %q, want key digest prefix", key)
	}
	if strings.Contains(key, "super-secret-key") {
		t.Fatalf("key digest leaked credential: %q", key)
	}

	anonymous := httptest.NewRequest(http.MethodGet, "/v1/memories", nil)
	anonymous.RemoteAddr = "198.51.100.7:4321"
	if got := rateLimitClientKey(anonymous); got != "ip:198.51.100.7" {
		t.Fatalf("anonymous key = %q, want remote host", got)
	}
}

func TestRequestRateLimiterEvictsIdleBuckets(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	limiter := &requestRateLimiter{
		limit:   1,
		burst:   1,
		now:     func() time.Time { return now },
		buckets: map[string]*rateLimitBucket{"stale": {limiter: rate.NewLimiter(1, 1), lastSeen: now.Add(-2 * rateLimitIdleTTL)}},
		swept:   now.Add(-2 * rateLimitSweepInterval),
	}
	if !limiter.allow("fresh", now) {
		t.Fatal("fresh client was rejected")
	}
	if _, ok := limiter.buckets["stale"]; ok {
		t.Fatal("idle bucket was not evicted")
	}
	if _, ok := limiter.buckets["fresh"]; !ok {
		t.Fatal("fresh bucket was not tracked")
	}
}

func TestRequestRateLimiterBoundsTrackedClients(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	limiter := &requestRateLimiter{
		limit:   1,
		burst:   1,
		now:     func() time.Time { return now },
		buckets: make(map[string]*rateLimitBucket, maxTrackedClients),
		swept:   now,
	}
	for i := 0; i < maxTrackedClients; i++ {
		limiter.buckets[fmt.Sprintf("client-%05d", i)] = &rateLimitBucket{
			limiter:  rate.NewLimiter(1, 1),
			lastSeen: now.Add(time.Duration(i) * time.Millisecond),
		}
	}

	if !limiter.allow("overflow-client", now) {
		t.Fatal("overflow client was rejected on first request")
	}
	if _, ok := limiter.buckets["client-00000"]; ok {
		t.Fatal("oldest bucket was not evicted at the client cap")
	}
	if len(limiter.buckets) != maxTrackedClients {
		t.Fatalf("tracked buckets = %d, want %d", len(limiter.buckets), maxTrackedClients)
	}
}

func TestWithRequestRateLimitDisabledByDefault(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	for _, settings := range []struct {
		rps   float64
		burst int
	}{{0, 0}, {5, 0}, {0, 5}} {
		handler := withRequestRateLimit(next, settings.rps, settings.burst)
		for i := 0; i < 5; i++ {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, rateLimitedRequest("any-key"))
			if rec.Code != http.StatusNoContent {
				t.Fatalf("settings %+v attempt %d status = %d, want disabled limiter", settings, i, rec.Code)
			}
		}
	}
}

func rateLimitedRequest(apiKey string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/v1/memories/search", strings.NewReader(`{}`))
	req.Header.Set(auth.HeaderAPIKey, apiKey)
	req.RemoteAddr = "203.0.113.10:5000"
	return req
}
