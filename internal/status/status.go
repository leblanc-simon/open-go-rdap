// Package status contains the official RDAP status value descriptions
// as published by IANA.
// Source: https://www.iana.org/assignments/rdap-json-values/rdap-json-values.xml
package status

import (
	"strings"
	"unicode"
)

// i18nKeys maps the canonical RDAP value (lowercase, spaced) to
// an i18n translation key.
var i18nKeys = map[string]string{
	"validated":                  "status.validated",
	"renew prohibited":           "status.renew_prohibited",
	"update prohibited":          "status.update_prohibited",
	"transfer prohibited":        "status.transfer_prohibited",
	"delete prohibited":          "status.delete_prohibited",
	"proxy":                      "status.proxy",
	"private":                    "status.private",
	"removed":                    "status.removed",
	"obscured":                   "status.obscured",
	"associated":                 "status.associated",
	"active":                     "status.active",
	"inactive":                   "status.inactive",
	"locked":                     "status.locked",
	"pending create":             "status.pending_create",
	"pending renew":              "status.pending_renew",
	"pending transfer":           "status.pending_transfer",
	"pending update":             "status.pending_update",
	"pending delete":             "status.pending_delete",
	"add period":                 "status.add_period",
	"auto renew period":          "status.auto_renew_period",
	"client delete prohibited":   "status.client_delete_prohibited",
	"client hold":                "status.client_hold",
	"client renew prohibited":    "status.client_renew_prohibited",
	"client transfer prohibited": "status.client_transfer_prohibited",
	"client update prohibited":   "status.client_update_prohibited",
	"pending restore":            "status.pending_restore",
	"redemption period":          "status.redemption_period",
	"renew period":               "status.renew_period",
	"server delete prohibited":   "status.server_delete_prohibited",
	"server renew prohibited":    "status.server_renew_prohibited",
	"server transfer prohibited": "status.server_transfer_prohibited",
	"server update prohibited":   "status.server_update_prohibited",
	"server hold":                "status.server_hold",
	"transfer period":            "status.transfer_period",
	"administrative":             "status.administrative",
	"reserved":                   "status.reserved",
}

// Describe returns the i18n translation key associated with a status value,
// or an empty string if the value is unknown.
// Accepts both common forms:
//   - RDAP canonical: "client delete prohibited"
//   - EPP camelCase:  "clientDeleteProhibited"
//
// A trailing URL-like suffix (e.g. EPP URL) is ignored.
func Describe(raw string) string {
	key := normalize(raw)
	return i18nKeys[key]
}

func normalize(s string) string {
	// Remove URL-like tokens (e.g. EPP suffix
	// "https://icann.org/epp#clientDeleteProhibited") while
	// keeping canonical multi-word RDAP values.
	fields := strings.Fields(s)
	var kept []string
	for _, f := range fields {
		if strings.Contains(f, "://") {
			continue
		}
		kept = append(kept, f)
	}
	s = strings.Join(kept, " ")
	if s == "" {
		return ""
	}

	// camelCase → "camel case" (insert a space before each uppercase
	// letter preceded by a lowercase letter or digit).
	var b strings.Builder
	b.Grow(len(s) + 4)
	var prev rune
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(prev) || unicode.IsDigit(prev)) {
			b.WriteByte(' ')
		}
		b.WriteRune(unicode.ToLower(r))
		prev = r
	}
	return b.String()
}
