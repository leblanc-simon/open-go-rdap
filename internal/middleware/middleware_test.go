package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"leblanc.io/open-go-base/i18n"
)

// testBundle loads the on-disk locale files (shared with the running binary,
// which embeds the same directory) so rate-limit responses can be localized.
func testBundle(t *testing.T) *i18n.Bundle {
	t.Helper()
	b, err := i18n.NewFS(os.DirFS("../../locales"), ".", "en")
	if err != nil {
		t.Fatalf("load locales: %v", err)
	}
	return b
}

func TestSecurityHeaders(t *testing.T) {
	h := SecurityHeaders()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

func TestCORS_AllowsConfiguredOrigin(t *testing.T) {
	const origin = "https://app.example.com"
	h := CORS(origin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", origin)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, origin)
	}
}

func TestCORS_DisabledWhenEmpty(t *testing.T) {
	h := CORS("")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://anything.example.com")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("CORS désactivé attendu, mais Allow-Origin = %q", got)
	}
	if rr.Code != http.StatusOK {
		t.Errorf("requête devrait passer, code = %d", rr.Code)
	}
}

func TestRateLimiter_TooManyRequestsJSON(t *testing.T) {
	mw, err := NewRateLimiter(1, nil, testBundle(t))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	if body := rr2.Body.String(); !strings.HasPrefix(body, `{"error":`) {
		t.Errorf("body = %q, want a localized JSON error", body)
	}
}

func TestRateLimiter_StaticBypass(t *testing.T) {
	mw, err := NewRateLimiter(1, nil, testBundle(t))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Bien au-delà du seuil : /static/ ne doit jamais être limité.
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/static/css/main.css", nil)
		req.RemoteAddr = "9.9.9.9:1000"
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("static request %d: status = %d, want 200 (bypass)", i, rr.Code)
		}
	}
}

func TestRateLimiter_InvalidTrustedProxy(t *testing.T) {
	if _, err := NewRateLimiter(10, []string{"not-an-ip"}, testBundle(t)); err == nil {
		t.Error("attendu une erreur pour un proxy de confiance invalide")
	}
}

// Sans proxy de confiance, la clé de limitation est RemoteAddr : faire varier
// X-Forwarded-For ne doit PAS octroyer un nouveau quota (défense anti-usurpation).
func TestRateLimiter_IgnoresXFFWithoutTrustedProxy(t *testing.T) {
	mw, err := NewRateLimiter(1, nil, testBundle(t))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req1 := httptest.NewRequest(http.MethodGet, "/api/lookup", nil)
	req1.RemoteAddr = "9.9.9.9:1000"
	req1.Header.Set("X-Forwarded-For", "1.1.1.1")
	rr1 := httptest.NewRecorder()
	h.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("première requête : status = %d, want 200", rr1.Code)
	}

	// Même pair, IP client X-Forwarded-For différente : doit être limitée
	// (XFF ignoré car aucun proxy de confiance n'est configuré).
	req2 := httptest.NewRequest(http.MethodGet, "/api/lookup", nil)
	req2.RemoteAddr = "9.9.9.9:1000"
	req2.Header.Set("X-Forwarded-For", "2.2.2.2")
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusTooManyRequests {
		t.Fatalf("XFF non fiable devrait être ignoré : status = %d, want 429", rr2.Code)
	}
}

// Derrière un proxy de confiance, la clé provient de X-Forwarded-For : deux IP
// clientes distinctes derrière le même proxy obtiennent chacune leur quota.
func TestRateLimiter_HonorsXFFWithTrustedProxy(t *testing.T) {
	mw, err := NewRateLimiter(1, []string{"9.9.9.9"}, testBundle(t))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, client := range []string{"1.1.1.1", "2.2.2.2"} {
		req := httptest.NewRequest(http.MethodGet, "/api/lookup", nil)
		req.RemoteAddr = "9.9.9.9:1000"
		req.Header.Set("X-Forwarded-For", client)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("client %s via proxy de confiance : status = %d, want 200", client, rr.Code)
		}
	}
}

// Le corps du 429 doit contenir le message traduit négocié via Accept-Language,
// pas seulement l'enveloppe JSON.
func TestRateLimiter_LocalizedMessage(t *testing.T) {
	mw, err := NewRateLimiter(1, nil, testBundle(t))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	newReq := func() *http.Request {
		req := httptest.NewRequest(http.MethodGet, "/api/lookup", nil)
		req.RemoteAddr = "9.9.9.9:1000"
		req.Header.Set("Accept-Language", "fr")
		return req
	}

	h.ServeHTTP(httptest.NewRecorder(), newReq()) // consomme le quota
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, newReq())

	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rr.Code)
	}
	want := testBundle(t).Localizer("fr", "").T("error.rate_limit")
	if want == "" || want == "error.rate_limit" {
		t.Fatalf("traduction FR de error.rate_limit absente : %q", want)
	}
	if body := rr.Body.String(); !strings.Contains(body, want) {
		t.Errorf("corps = %q, doit contenir le message FR %q", body, want)
	}
}

// Une origine hors allowlist ne doit jamais être reflétée dans
// Access-Control-Allow-Origin, tout en laissant la requête atteindre le handler.
func TestCORS_RejectsDisallowedOrigin(t *testing.T) {
	const allowed = "https://app.example.com"
	h := CORS(allowed)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("origine non autorisée ne doit pas être reflétée, Allow-Origin = %q", got)
	}
	if rr.Code != http.StatusOK {
		t.Errorf("la requête doit tout de même atteindre le handler, code = %d", rr.Code)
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
