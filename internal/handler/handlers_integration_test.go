package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"rdap-lookup/internal/bootstrap"
	"rdap-lookup/internal/rdap"
)

func fakeIP(i int) string  { return fmt.Sprintf("10.0.%d.%d", i>>8, i&0xff) }
func timeStale() time.Time { return time.Now().Add(-10 * time.Minute) }

// newTestApp builds an App with a minimal in-memory template filesystem and
// fresh bootstrap/RDAP clients. No network I/O happens in any test that stops
// before the domain reaches rdap.Client.Lookup — sanitization and the
// "missing dot" guard short-circuit before the network.
func newTestApp(t *testing.T) *App {
	t.Helper()

	tmplFS := fstest.MapFS{
		"index.html":  {Data: []byte(`<!doctype html><title>index {{lang}}</title>`)},
		"about.html":  {Data: []byte(`<!doctype html><title>about {{lang}}</title>`)},
		"result.html": {Data: []byte(`<!doctype html><title>result</title><main>{{.Domain}}|{{.Error}}</main>`)},
	}

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	reg := bootstrap.New()
	a := &App{
		Reg:        reg,
		RdapCl:     rdap.NewClient(reg),
		Limiter:    NewRateLimiter(ctx, 100),
		TemplateFS: tmplFS,
	}
	a.InitTemplates()
	return a
}

func TestApiHandler_MissingQuery(t *testing.T) {
	a := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/lookup", nil)
	rr := httptest.NewRecorder()

	a.ApiHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q, want application/json*", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if body["error"] == "" {
		t.Fatal("expected error field in JSON body")
	}
}

func TestApiHandler_InvalidDomainNoDot(t *testing.T) {
	a := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/lookup?query=localhost", nil)
	rr := httptest.NewRecorder()

	a.ApiHandler(rr, req)

	// Short-circuits in lookupDomain before any network I/O.
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rr.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if body["error"] == nil || body["error"] == "" {
		t.Fatal("expected non-empty error for invalid domain")
	}
}

func TestApiHandler_DomainAlias(t *testing.T) {
	// The "domain" query parameter is a backward-compat alias for "query".
	a := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/lookup?domain=", nil)
	rr := httptest.NewRecorder()

	a.ApiHandler(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("empty domain alias: status = %d, want 400", rr.Code)
	}
}

func TestLookupHandler_EmptyQueryRedirects(t *testing.T) {
	a := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/lookup", nil)
	rr := httptest.NewRecorder()

	a.LookupHandler(rr, req)

	if rr.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "/" {
		t.Fatalf("location = %q, want /", loc)
	}
}

func TestLookupHandler_InvalidDomainRenders(t *testing.T) {
	a := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/lookup?query=nodot", nil)
	rr := httptest.NewRecorder()

	a.LookupHandler(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("content-type = %q, want text/html*", ct)
	}
	body, _ := io.ReadAll(rr.Body)
	if !strings.Contains(string(body), "result") {
		t.Fatalf("body does not contain rendered result template: %q", body)
	}
}

func TestCorsMiddleware_SecurityHeaders(t *testing.T) {
	a := newTestApp(t)
	h := a.CorsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

func TestRateLimitMiddleware_TooManyRequests(t *testing.T) {
	a := newTestApp(t)
	// Override with a strict rate.
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	a.Limiter = NewRateLimiter(ctx, 1)

	h := a.RateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

func TestRateLimiter_EvictsBeyondThreshold(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	rl := NewRateLimiter(ctx, 1)

	// Fill past the threshold with stale entries; new allow() should trigger
	// inline eviction, not unbounded growth.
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
