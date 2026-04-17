package handler

import (
	"log"
	"net/http"

	"rdap-lookup/internal/i18n"
)

func (a *App) IndexHandler(w http.ResponseWriter, r *http.Request) {
	lang := detectLang(r)
	if err := a.renderLocalized(w, a.indexTmpl, http.StatusOK, lang, nil); err != nil {
		log.Printf("[tmpl] index: %v", err)
		http.Error(w, i18n.T(lang, "error.internal"), http.StatusInternalServerError)
		return
	}
}
