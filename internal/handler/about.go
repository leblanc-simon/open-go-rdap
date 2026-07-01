package handler

import (
	"log/slog"
	"net/http"
)

func (a *App) AboutHandler(w http.ResponseWriter, r *http.Request) {
	loc := a.localizer(r)
	if err := a.renderLocalized(w, a.aboutTmpl, http.StatusOK, loc, nil); err != nil {
		slog.Error("tmpl: about render error", "err", err)
		http.Error(w, loc.T("error.internal"), http.StatusInternalServerError)
		return
	}
}
