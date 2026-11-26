package app

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/FelixSeptem/stele/internal/auth"
	"golang.org/x/time/rate"
)

const (
	rateLimitIdleTTL       = 10 * time.Minute
	rateLimitSweepInterval = time.Minute
	maxTrackedClients      = 10000
)

// withRequestRateLimit applies an opt-in, per-replica token bucket keyed by a
// credential digest or the remote host. Zero settings keep admission disabled.
func withRequestRateLimit(next http.Handler, rps float64, burst int) http.Handler {
	if rps <= 0 || burst <= 0 {
		return next
	}
	limiter := &requestRateLimiter{
		limit:   rate.Limit(rps),
		burst:   burst,
		buckets: make(map[string]*rateLimitBucket),
		now:     time.Now,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rateLimitExemptPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if !limiter.allow(rateLimitClientKey(r), limiter.now()) {
			w.Header().Set("Retry-After", "1")
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func rateLimitExemptPath(path string) bool {
	switch path {
	case "/health", "/livez", "/ready", "/readyz", "/metrics":
		return true
	default:
		return false
	}
}

// rateLimitClientKey never retains the raw credential: it returns a truncated
// digest of the presented API key, and only falls back to the remote host when
// no key was supplied.
func rateLimitClientKey(r *http.Request) string {
	if key := r.Header.Get(auth.HeaderAPIKey); key != "" {
		sum := sha256.Sum256([]byte(key))
		return "key:" + hex.EncodeToString(sum[:8])
	}
	host := r.RemoteAddr
	if trimmed, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		host = trimmed
	}
	return "ip:" + host
}

type rateLimitBucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type requestRateLimiter struct {
	limit   rate.Limit
	burst   int
	now     func() time.Time
	mu      sync.Mutex
	buckets map[string]*rateLimitBucket
	swept   time.Time
}

func (l *requestRateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweepLocked(now)
	if _, exists := l.buckets[key]; !exists && len(l.buckets) >= maxTrackedClients {
		l.evictOldestLocked()
	}
	bucket, ok := l.buckets[key]
	if !ok {
		bucket = &rateLimitBucket{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.buckets[key] = bucket
	}
	bucket.lastSeen = now
	return bucket.limiter.AllowN(now, 1)
}

func (l *requestRateLimiter) sweepLocked(now time.Time) {
	if now.Sub(l.swept) < rateLimitSweepInterval {
		return
	}
	for key, bucket := range l.buckets {
		if now.Sub(bucket.lastSeen) > rateLimitIdleTTL {
			delete(l.buckets, key)
		}
	}
	l.swept = now
}

func (l *requestRateLimiter) evictOldestLocked() {
	var oldestKey string
	var oldestSeen time.Time
	for key, bucket := range l.buckets {
		if oldestKey == "" || bucket.lastSeen.Before(oldestSeen) {
			oldestKey, oldestSeen = key, bucket.lastSeen
		}
	}
	if oldestKey != "" {
		delete(l.buckets, oldestKey)
	}
}
