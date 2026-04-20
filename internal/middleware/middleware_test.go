package middleware

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fakeIP(i int) string  { return fmt.Sprintf("10.0.%d.%d", i>>8, i&0xff) }
func timeStale() time.Time { return time.Now().Add(-10 * time.Minute) }

func TestRateLimiterAllow(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	rl := NewRateLimiter(ctx, 3)
	ip := "192.168.1.1"

	for i := range 3 {
		if !rl.allow(ip) {
			t.Errorf("request %d should be allowed", i+1)
		}
	}
	if rl.allow(ip) {
		t.Error("4th request should be denied")
	}
}

func TestRateLimiterDifferentIPs(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	rl := NewRateLimiter(ctx, 1)

	if !rl.allow("1.1.1.1") {
		t.Error("first IP should be allowed")
	}
	if !rl.allow("2.2.2.2") {
		t.Error("second IP should be allowed")
	}
	if rl.allow("1.1.1.1") {
		t.Error("first IP should be denied (limit reached)")
	}
}

func TestRateLimiterCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	rl := NewRateLimiter(ctx, 1)
	rl.allow("old-ip")

	rl.mu.Lock()
	rl.visitors["old-ip"].lastReset = time.Now().Add(-10 * time.Minute)
	rl.mu.Unlock()

	rl.cleanup()

	rl.mu.Lock()
	_, exists := rl.visitors["old-ip"]
	rl.mu.Unlock()

	if exists {
		t.Error("old entry should have been cleaned up")
	}
}

func TestRateLimiter_EvictsBeyondThreshold(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	rl := NewRateLimiter(ctx, 1)

	rl.mu.Lock()
	for i := 0; i < maxVisitors+5; i++ {
		rl.visitors[fakeIP(i)] = &visitor{tokens: 0, lastReset: timeStale()}
	}
	rl.mu.Unlock()

	rl.allow("new-client")

	rl.mu.Lock()
	size := len(rl.visitors)
	rl.mu.Unlock()
	if size > maxVisitors {
		t.Fatalf("visitors map size = %d, want <= %d after eviction", size, maxVisitors)
	}
}

func TestExtractIP(t *testing.T) {
	// Configure 9.9.9.9 as a trusted proxy so XFF/XRI headers are honoured
	SetTrustedProxies([]string{"9.9.9.9"})
	t.Cleanup(func() { SetTrustedProxies(nil) })

	tests := []struct {
		name       string
		xff        string
		xri        string
		remoteAddr string
		want       string
	}{
		{"X-Forwarded-For", "1.2.3.4, 5.6.7.8", "", "9.9.9.9:1234", "1.2.3.4"},
		{"X-Real-IP", "", "10.0.0.1", "9.9.9.9:1234", "10.0.0.1"},
		{"RemoteAddr with port", "", "", "192.168.1.1:5678", "192.168.1.1"},
		{"RemoteAddr without port", "", "", "192.168.1.1", "192.168.1.1"},
		{"XFF ignored from untrusted", "1.2.3.4", "", "8.8.8.8:1234", "8.8.8.8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &http.Request{
				RemoteAddr: tt.remoteAddr,
				Header:     http.Header{},
			}
			if tt.xff != "" {
				r.Header.Set("X-Forwarded-For", tt.xff)
			}
			if tt.xri != "" {
				r.Header.Set("X-Real-IP", tt.xri)
			}
			if got := ExtractIP(r); got != tt.want {
				t.Errorf("ExtractIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCors_SecurityHeaders(t *testing.T) {
	h := Cors("")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "SAMEORIGIN",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for k, v := range want {
		if got := rr.Header().Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	if csp := rr.Header().Get("Content-Security-Policy"); csp == "" {
		t.Error("Content-Security-Policy header missing")
	}
}

func TestRateLimit_TooManyRequests(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	rl := NewRateLimiter(ctx, 1)

	h := RateLimit(rl)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/lookup", nil)
	req.RemoteAddr = "9.9.9.9:1000"

	rr1 := httptest.NewRecorder()
	h.ServeHTTP(rr1, req)
	if rr1.Code != http.StatusOK {
		t.Fatalf("first request: status = %d, want 200", rr1.Code)
	}

	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req)
	if rr2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: status = %d, want 429", rr2.Code)
	}
	if ct := rr2.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q, want application/json*", ct)
	}
}

func TestLink_SetsHeader(t *testing.T) {
	h := Link()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	link := rr.Header().Get("Link")
	if link == "" {
		t.Fatal("Link header missing")
	}
	if !strings.Contains(link, "rel=preload") {
		t.Errorf("Link header missing preload hint: %q", link)
	}
	if !strings.Contains(link, "/static/css/main.css") {
		t.Errorf("Link header missing main.css: %q", link)
	}
}
