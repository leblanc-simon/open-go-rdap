package handler

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestSanitize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// Domains
		{"  Example.COM  ", "example.com"},
		{"https://www.example.com/path?q=1", "example.com"},
		{"http://example.com/", "example.com"},
		{"example.com.", "example.com"},
		{"ex<script>ample.com", "exscriptample.com"},
		{"  ", ""},
		{"EXAMPLE.COM", "example.com"},

		// IP (passthrough)
		{"8.8.8.8", "8.8.8.8"},
		{"  8.8.8.8  ", "8.8.8.8"},
		{"2001:4860:4860::8888", "2001:4860:4860::8888"},

		// ASN (uppercase)
		{"as15169", "AS15169"},
		{"AS15169", "AS15169"},
		{"  as1  ", "AS1"},
	}
	for _, tt := range tests {
		if got := sanitize(tt.input); got != tt.want {
			t.Errorf("sanitize(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestRateLimiterAllow(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	rl := NewRateLimiter(ctx, 3)
	ip := "192.168.1.1"

	// First 3 requests should pass
	for i := range 3 {
		if !rl.allow(ip) {
			t.Errorf("request %d should be allowed", i+1)
		}
	}
	// 4th should be denied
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

	// Simulate an old entry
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

func TestExtractIP(t *testing.T) {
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
			if got := extractIP(r); got != tt.want {
				t.Errorf("extractIP() = %q, want %q", got, tt.want)
			}
		})
	}
}
