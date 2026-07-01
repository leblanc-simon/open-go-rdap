package handler

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/idna"

	"leblanc.io/open-go-base/i18n"

	"rdap-lookup/internal/bootstrap"
	domainutil "rdap-lookup/internal/domain"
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
	I18n       *i18n.Bundle
	indexTmpl  *template.Template
	resultTmpl *template.Template
	aboutTmpl  *template.Template
	TemplateFS fs.FS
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

// maxInputLength is the maximum allowed length for a query input.
// 253 is the max length for a FQDN; we allow a small margin for prefixes like "AS".
const maxInputLength = 253

// sanitize cleans the input based on the detected query type.
func sanitize(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if len(s) > maxInputLength {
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

// lookupTimeout is the maximum duration for a single lookup operation.
const lookupTimeout = 30 * time.Second

func (a *App) lookup(parentCtx context.Context, raw string, loc *i18n.Localizer) *model.DomainInfo {
	ctx, cancel := context.WithTimeout(parentCtx, lookupTimeout)
	defer cancel()

	input := sanitize(raw)
	if input == "" {
		return &model.DomainInfo{
			Domain: raw,
			Error:  loc.T("error.empty_query"),
		}
	}

	qt := query.Detect(input)

	switch qt {
	case query.TypeIPv4, query.TypeIPv6:
		return a.lookupIP(ctx, input)
	case query.TypeASN:
		return a.lookupASN(ctx, input, loc)
	default:
		return a.lookupDomain(ctx, input, raw, loc)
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

func (a *App) lookupASN(ctx context.Context, input string, loc *i18n.Localizer) *model.DomainInfo {
	// Extract AS number
	asnStr := strings.TrimPrefix(strings.ToUpper(input), "AS")
	asnNum, err := strconv.ParseUint(asnStr, 10, 32)
	if err != nil {
		return &model.DomainInfo{
			Domain:    input,
			QueryType: model.QueryASN,
			Error:     loc.T("error.invalid_asn", map[string]any{"Input": input}),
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

func (a *App) lookupDomain(ctx context.Context, domain, raw string, loc *i18n.Localizer) *model.DomainInfo {
	if !strings.Contains(domain, ".") {
		return &model.DomainInfo{
			Domain: raw,
			Error:  loc.T("error.invalid_domain"),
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
		slog.Debug("lookup: RDAP unavailable, WHOIS fallback", "domain", domain)
		wInfo, wErr := whois.Lookup(ctx, domain)
		if wErr != nil {
			return &model.DomainInfo{
				Domain: domain,
				Source: model.SourceNone,
				Error: loc.T("error.rdap_whois_failed", map[string]any{
					"TLD": domainutil.ExtractTLD(domain),
					"Err": wErr,
				}),
			}
		}
		return wInfo
	}

	// 3. Other RDAP error
	return &model.DomainInfo{Domain: domain, Error: err.Error()}
}

// ─── Template helpers ─────────────────────────────────────────────────────────

func (a *App) buildFuncMap(loc *i18n.Localizer) template.FuncMap {
	return template.FuncMap{
		// T accepts an optional template-data argument (map[string]any); the
		// templates only ever call it with a bare message ID.
		"T": loc.T,
		// rawHTML is reserved for pre-validated i18n strings that embed
		// controlled markup (e.g. "<code>…</code>"). Never pass user input
		// or dynamic data through this helper — it bypasses html/template
		// escaping and would enable XSS.
		"rawHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
		// Emit only the base language subtag ("fr", "zh"). loc.Lang() is the
		// matcher's tag, which for a region-qualified Accept-Language (e.g.
		// "fr-FR", what real browsers send) carries a Unicode "u-rg" extension
		// (fr-u-rg-frzzzz). Base() strips it back to a clean <html lang> value.
		"lang": func() string { base, _ := loc.Lang().Base(); return base.String() },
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
				return loc.T(key)
			}
			return ""
		},
		"statusTitle": func(s string) string {
			if key := status.Describe(s); key != "" {
				return s + " — " + loc.T(key)
			}
			return s
		},
		// Bootstrap status — closures capture reg at call time
		"bootstrapCount": func() int { return a.Reg.ServiceCount() },
		"bootstrapDate":  func() string { return a.Reg.Publication() },
		"bootstrapAge": func() string {
			t := a.Reg.LoadedAt()
			if t.IsZero() {
				return loc.T("bootstrap.not_loaded")
			}
			d := time.Since(t).Round(time.Minute)
			if d < time.Minute {
				return loc.T("bootstrap.just_now")
			}
			return loc.T("bootstrap.ago", map[string]any{"Duration": d.String()})
		},
	}
}

func (a *App) InitTemplates() {
	// Parse with a dummy funcmap (default language) — the real, request-scoped
	// funcmap is rebound per request in renderLocalized.
	fm := a.buildFuncMap(a.I18n.Localizer("", ""))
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
func (a *App) renderLocalized(w http.ResponseWriter, tmpl *template.Template, statusCode int, loc *i18n.Localizer, data any) error {
	clone, err := tmpl.Clone()
	if err != nil {
		return err
	}
	clone.Funcs(a.buildFuncMap(loc))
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

// localizer builds a request-scoped Localizer: the ?lang= query parameter wins,
// otherwise the Accept-Language header is negotiated, with the bundle's default
// language as the final fallback.
func (a *App) localizer(r *http.Request) *i18n.Localizer {
	return a.I18n.FromRequest(r)
}
