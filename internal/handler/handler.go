package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/net/idna"

	"rdap-lookup/internal/bootstrap"
	domainutil "rdap-lookup/internal/domain"
	"rdap-lookup/internal/i18n"
	"rdap-lookup/internal/model"
	"rdap-lookup/internal/query"
	"rdap-lookup/internal/rdap"
	"rdap-lookup/internal/status"
	"rdap-lookup/internal/whois"
)

// ─── App holds the application state ──────────────────────────────────────────

type App struct {
	Reg        *bootstrap.Registry
	RdapCl     *rdap.Client
	indexTmpl  *template.Template
	resultTmpl *template.Template
	aboutTmpl  *template.Template
	CorsOrigin string
	Limiter    *RateLimiter
	TemplateFS fs.FS
	Debug      bool
}

// ─── Rate Limiter (token bucket per IP) ───────────────────────────────────────

// maxVisitors caps the rate limiter map size to prevent memory exhaustion
// from adversarial clients rotating source IPs. When exceeded, cleanup uses
// a more aggressive cutoff to reclaim entries faster.
const maxVisitors = 10000

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rate     int // allowed requests per minute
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
	// Periodic cleanup of expired entries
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

	// Refill tokens if a minute has elapsed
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

// ─── Input sanitization ──────────────────────────────────────────────────────

// sanitizeDomain cleans a domain name input.
func sanitizeDomain(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	for _, pfx := range []string{"https://", "http://", "www."} {
		s = strings.TrimPrefix(s, pfx)
	}
	if i := strings.Index(s, "/"); i != -1 {
		s = s[:i]
	}
	if i := strings.Index(s, "?"); i != -1 {
		s = s[:i]
	}
	s = strings.TrimSuffix(s, ".")
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '.' {
			b.WriteRune(r)
		}
	}
	s = b.String()

	// IDN → punycode conversion if needed
	ascii, err := idna.Lookup.ToASCII(s)
	if err == nil {
		s = ascii
	}

	return s
}

// sanitize cleans the input based on the detected query type.
func sanitize(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}

	qt := query.Detect(s)
	switch qt {
	case query.TypeIPv4, query.TypeIPv6:
		// For IPs, keep as-is (just trim)
		return s
	case query.TypeASN:
		// Normalize to uppercase: AS15169
		return strings.ToUpper(s)
	default:
		return sanitizeDomain(s)
	}
}

// ─── Main lookup logic ────────────────────────────────────────────────────────

func (a *App) lookup(ctx context.Context, raw string, lang i18n.Lang) *model.DomainInfo {
	input := sanitize(raw)
	if input == "" {
		return &model.DomainInfo{
			Domain: raw,
			Error:  i18n.T(lang, "error.empty_query"),
		}
	}

	qt := query.Detect(input)

	switch qt {
	case query.TypeIPv4, query.TypeIPv6:
		return a.lookupIP(ctx, input)
	case query.TypeASN:
		return a.lookupASN(ctx, input, lang)
	default:
		return a.lookupDomain(ctx, input, raw, lang)
	}
}

func (a *App) lookupIP(ctx context.Context, ip string) *model.DomainInfo {
	info, err := a.RdapCl.LookupIP(ctx, ip)
	if err != nil {
		return &model.DomainInfo{
			Domain:    ip,
			QueryType: model.QueryIP,
			Error:     err.Error(),
		}
	}
	return info
}

func (a *App) lookupASN(ctx context.Context, input string, lang i18n.Lang) *model.DomainInfo {
	// Extract AS number
	asnStr := strings.TrimPrefix(strings.ToUpper(input), "AS")
	asnNum, err := strconv.ParseUint(asnStr, 10, 32)
	if err != nil {
		return &model.DomainInfo{
			Domain:    input,
			QueryType: model.QueryASN,
			Error:     fmt.Sprintf(i18n.T(lang, "error.invalid_asn"), input),
		}
	}

	info, err := a.RdapCl.LookupASN(ctx, uint32(asnNum))
	if err != nil {
		return &model.DomainInfo{
			Domain:    input,
			QueryType: model.QueryASN,
			Error:     err.Error(),
		}
	}
	return info
}

func (a *App) lookupDomain(ctx context.Context, domain, raw string, lang i18n.Lang) *model.DomainInfo {
	if !strings.Contains(domain, ".") {
		return &model.DomainInfo{
			Domain: raw,
			Error:  i18n.T(lang, "error.invalid_domain"),
		}
	}

	// 1. Try RDAP (IANA bootstrap → direct server → rdap.org fallback)
	info, err := a.RdapCl.Lookup(ctx, domain)
	if err == nil {
		return info
	}

	// 2. TLD missing from bootstrap → WHOIS fallback
	var noRDAP *model.NoRDAPError
	if errors.As(err, &noRDAP) {
		if a.Debug {
			log.Printf("[lookup] %s: RDAP unavailable → WHOIS fallback", domain)
		}
		wInfo, wErr := whois.Lookup(ctx, domain)
		if wErr != nil {
			return &model.DomainInfo{
				Domain: domain,
				Source: model.SourceNone,
				Error: fmt.Sprintf(
					i18n.T(lang, "error.rdap_whois_failed"),
					domainutil.ExtractTLD(domain), wErr,
				),
			}
		}
		return wInfo
	}

	// 3. Other RDAP error
	return &model.DomainInfo{Domain: domain, Error: err.Error()}
}

// ─── Template helpers ─────────────────────────────────────────────────────────

func (a *App) buildFuncMap(lang i18n.Lang) template.FuncMap {
	return template.FuncMap{
		"T": i18n.For(lang),
		// rawHTML is reserved for pre-validated i18n strings that embed
		// controlled markup (e.g. "<code>…</code>"). Never pass user input
		// or dynamic data through this helper — it bypasses html/template
		// escaping and would enable XSS.
		"rawHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
		"lang": func() string { return string(lang) },
		"splitDomain": func(d string) []string {
			i := strings.Index(d, ".")
			if i == -1 {
				return []string{d, ""}
			}
			return []string{d[:i], d[i+1:]}
		},
		"statusClass": func(s string) string {
			s = strings.ToLower(s)
			switch {
			case strings.Contains(s, "ok") || strings.Contains(s, "active"):
				return "status-ok"
			case strings.Contains(s, "lock") || strings.Contains(s, "prohibited"):
				return "status-lock"
			case strings.Contains(s, "pending"):
				return "status-pending"
			case strings.Contains(s, "hold"):
				return "status-hold"
			default:
				return "status-other"
			}
		},
		"isRDAP":   func(s model.Source) bool { return s == model.SourceRDAP },
		"isWhois":  func(s model.Source) bool { return s == model.SourceWhois },
		"isIP":     func(qt model.QueryType) bool { return qt == model.QueryIP },
		"isASN":    func(qt model.QueryType) bool { return qt == model.QueryASN },
		"isDomain": func(qt model.QueryType) bool { return qt == "" || qt == model.QueryDomain },
		"statusDesc": func(s string) string {
			if key := status.Describe(s); key != "" {
				return i18n.T(lang, key)
			}
			return ""
		},
		"statusTitle": func(s string) string {
			if key := status.Describe(s); key != "" {
				return s + " — " + i18n.T(lang, key)
			}
			return s
		},
		// Bootstrap status — closures capture reg at call time
		"bootstrapCount": func() int { return a.Reg.ServiceCount() },
		"bootstrapDate":  func() string { return a.Reg.Publication() },
		"bootstrapAge": func() string {
			t := a.Reg.LoadedAt()
			if t.IsZero() {
				return i18n.T(lang, "bootstrap.not_loaded")
			}
			d := time.Since(t).Round(time.Minute)
			if d < time.Minute {
				return i18n.T(lang, "bootstrap.just_now")
			}
			return fmt.Sprintf(i18n.T(lang, "bootstrap.ago"), d)
		},
	}
}

func (a *App) InitTemplates() {
	// Parse with a dummy funcmap (En) — real funcmap is set per-request
	fm := a.buildFuncMap(i18n.En)
	a.indexTmpl = template.Must(
		template.New("index.html").Funcs(fm).ParseFS(a.TemplateFS, "index.html"),
	)
	a.resultTmpl = template.Must(
		template.New("result.html").Funcs(fm).ParseFS(a.TemplateFS, "result.html"),
	)
	a.aboutTmpl = template.Must(
		template.New("about.html").Funcs(fm).ParseFS(a.TemplateFS, "about.html"),
	)
}

// renderLocalized clones a parsed template, overrides the FuncMap with the
// language-specific one, and renders the result.
func (a *App) renderLocalized(w http.ResponseWriter, tmpl *template.Template, statusCode int, lang i18n.Lang, data any) error {
	clone, err := tmpl.Clone()
	if err != nil {
		return err
	}
	clone.Funcs(a.buildFuncMap(lang))
	var buf bytes.Buffer
	if err := clone.Execute(&buf, data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "Accept-Language")
	if statusCode != 0 && statusCode != http.StatusOK {
		w.WriteHeader(statusCode)
	}
	if _, err := buf.WriteTo(w); err != nil {
		return err
	}
	return nil
}

// detectLang extracts the preferred language from the request.
func detectLang(r *http.Request) i18n.Lang {
	return i18n.Detect(r.Header.Get("Accept-Language"))
}

// ─── Middleware ────────────────────────────────────────────────────────────────

func (a *App) CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// 'unsafe-inline' for scripts is required by existing inline onclick
		// handlers (templates/index.html, result.html). Remove once those are
		// migrated to external event listeners.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'")
		if a.CorsOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", a.CorsOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			ip := extractIP(r)
			if !a.Limiter.allow(ip) {
				lang := detectLang(r)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusTooManyRequests)
				fmt.Fprintf(w, `{"error":%q}`, i18n.T(lang, "error.rate_limit"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func extractIP(r *http.Request) string {
	// Behind a reverse proxy
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if parts := strings.SplitN(xff, ",", 2); len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	// Fallback to RemoteAddr
	addr := r.RemoteAddr
	if i := strings.LastIndex(addr, ":"); i != -1 {
		return addr[:i]
	}
	return addr
}

// ─── Render helper ────────────────────────────────────────────────────────────

func renderTemplate(w http.ResponseWriter, tmpl *template.Template, statusCode int, data any) error {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if statusCode != 0 && statusCode != http.StatusOK {
		w.WriteHeader(statusCode)
	}
	if _, err := buf.WriteTo(w); err != nil {
		return err
	}
	return nil
}
