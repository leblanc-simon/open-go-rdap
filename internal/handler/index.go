package handler

import (
	"log/slog"
	"net/http"
)

func (a *App) IndexHandler(w http.ResponseWriter, r *http.Request) {
	loc := a.localizer(r)
	if err := a.renderLocalized(w, a.indexTmpl, http.StatusOK, loc, nil); err != nil {
		slog.Error("tmpl: index render error", "err", err)
		http.Error(w, loc.T("error.internal"), http.StatusInternalServerError)
		return
	}
}
