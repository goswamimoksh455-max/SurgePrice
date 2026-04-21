// FILE: api/internal/middleware/ratelimit.go
package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	requests map[string][]time.Time
	limit    int
	window   time.Duration
	maxIPs   int // BUG-37 fix: cap on tracked IPs to prevent unbounded growth
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
		maxIPs:   10000,
	}
	go func() {
		for range time.Tick(time.Minute) {
			rl.cleanup()
		}
	}()
	return rl
}

// extractIP parses just the IP from RemoteAddr (which includes port).
// BUG-36 fix: strip port so all connections from same IP share one bucket.
func extractIP(r *http.Request) string {
	// Prefer X-Forwarded-For for proxied environments
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := extractIP(r)
		rl.mu.Lock()
		now := time.Now()
		cutoff := now.Add(-rl.window)
		valid := make([]time.Time, 0)
		for _, t := range rl.requests[ip] {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}
		if len(valid) >= rl.limit {
			rl.mu.Unlock()
			http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}
		// BUG-37 fix: evict oldest entry if at capacity
		if len(rl.requests) >= rl.maxIPs {
			var oldestIP string
			var oldestTime time.Time
			first := true
			for k, times := range rl.requests {
				if len(times) > 0 {
					if first || times[0].Before(oldestTime) {
						oldestIP = k
						oldestTime = times[0]
						first = false
					}
				}
			}
			if oldestIP != "" {
				delete(rl.requests, oldestIP)
			}
		}
		rl.requests[ip] = append(valid, now)
		rl.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	cutoff := time.Now().Add(-rl.window)
	for ip, times := range rl.requests {
		valid := make([]time.Time, 0)
		for _, t := range times {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}
		if len(valid) == 0 {
			delete(rl.requests, ip)
		} else {
			rl.requests[ip] = valid
		}
	}
}
