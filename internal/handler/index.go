package handler

import (
	"log/slog"
	"net/http"

	"rdap-lookup/internal/i18n"
)

func (a *App) IndexHandler(w http.ResponseWriter, r *http.Request) {
	lang := detectLang(r)
	if err := a.renderLocalized(w, a.indexTmpl, http.StatusOK, lang, nil); err != nil {
		slog.Error("tmpl: index render error", "err", err)
		http.Error(w, i18n.T(lang, "error.internal"), http.StatusInternalServerError)
		return
	}
}
