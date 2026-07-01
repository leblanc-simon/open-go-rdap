package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"leblanc.io/open-go-base/i18n"

	"rdap-lookup/internal/bootstrap"
	"rdap-lookup/internal/rdap"
)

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

	bundle, err := i18n.NewFS(os.DirFS("../../locales"), ".", "en")
	if err != nil {
		t.Fatalf("load locales: %v", err)
	}

	reg := bootstrap.New()
	a := &App{
		Reg:        reg,
		RdapCl:     rdap.NewClient(reg),
		I18n:       bundle,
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
