package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"rdap-lookup/internal/i18n"
)

// maxVisitors caps the rate limiter map size to prevent memory exhaustion
// from adversarial clients rotating source IPs. When exceeded, cleanup uses
// a more aggressive cutoff to reclaim entries faster.
const maxVisitors = 10000

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rate     int
}

type visitor struct {
	tokens    int
	lastReset time.Time
}

func NewRateLimiter(ctx context.Context, ratePerMinute int) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		rate:     ratePerMinute,
	}
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				rl.cleanup()
			}
		}
	}()
	return rl
}

func (rl *RateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[ip]
	now := time.Now()

	if !exists {
		// Opportunistic inline cleanup when the map is saturated. Prevents
		// unbounded growth under IP-rotation flood attacks.
		if len(rl.visitors) >= maxVisitors {
			rl.evictLocked(now.Add(-1 * time.Minute))
		}
		rl.visitors[ip] = &visitor{tokens: rl.rate - 1, lastReset: now}
		return true
	}

	if time.Since(v.lastReset) >= time.Minute {
		v.tokens = rl.rate
		v.lastReset = now
	}

	if v.tokens <= 0 {
		return false
	}

	v.tokens--
	return true
}

func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	cutoff := time.Now().Add(-5 * time.Minute)
	if len(rl.visitors) > maxVisitors {
		cutoff = time.Now().Add(-1 * time.Minute)
	}
	rl.evictLocked(cutoff)
}

// evictLocked removes visitor entries older than cutoff. Caller must hold rl.mu.
func (rl *RateLimiter) evictLocked(cutoff time.Time) {
	for ip, v := range rl.visitors {
		if v.lastReset.Before(cutoff) {
			delete(rl.visitors, ip)
		}
	}
}

// RateLimit enforces the token-bucket quota per client IP. Static assets
// bypass the check so assets shared across a page do not exhaust the budget.
func RateLimit(rl *RateLimiter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/static/") {
				ip := ExtractIP(r)
				if !rl.allow(ip) {
					lang := i18n.Detect(r.Header.Get("Accept-Language"))
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.WriteHeader(http.StatusTooManyRequests)
					fmt.Fprintf(w, `{"error":%q}`, i18n.T(lang, "error.rate_limit"))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
