package handler

import (
	"log/slog"
	"net/http"
	"strings"
)

func (a *App) LookupHandler(w http.ResponseWriter, r *http.Request) {
	loc := a.localizer(r)

	// Accept "query" or "domain" for backward compatibility
	q := strings.TrimSpace(r.URL.Query().Get("query"))
	if q == "" {
		q = strings.TrimSpace(r.URL.Query().Get("domain"))
	}
	if q == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	info := a.lookup(r.Context(), q, loc)

	statusCode := http.StatusOK
	if info.Error != "" {
		statusCode = http.StatusBadGateway
	}

	if err := a.renderLocalized(w, a.resultTmpl, statusCode, loc, info); err != nil {
		slog.Error("tmpl: result render error", "err", err)
		http.Error(w, loc.T("error.internal"), http.StatusInternalServerError)
		return
	}
}
