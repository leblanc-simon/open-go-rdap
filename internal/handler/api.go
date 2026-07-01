package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"rdap-lookup/internal/i18n"
)

// ApiHandler returns structured data as JSON.
func (a *App) ApiHandler(w http.ResponseWriter, r *http.Request) {
	lang := detectLang(r)

	// Accept "query" or "domain" for backward compatibility
	q := strings.TrimSpace(r.URL.Query().Get("query"))
	if q == "" {
		q = strings.TrimSpace(r.URL.Query().Get("domain"))
	}
	if q == "" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]string{"error": i18n.T(lang, "error.missing_query")}); err != nil {
			slog.Error("api: encode error", "err", err)
		}
		return
	}
	info := a.lookup(r.Context(), q, lang)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if info.Error != "" {
		w.WriteHeader(http.StatusBadGateway)
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(info.ToAPIResponse()); err != nil {
		slog.Error("api: encode error", "err", err)
	}
}
