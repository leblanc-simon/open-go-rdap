package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// StatusHandler exposes the IANA bootstrap state.
func (a *App) StatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	loaded := a.Reg.LoadedAt()
	if err := json.NewEncoder(w).Encode(map[string]any{
		"bootstrapServices": a.Reg.ServiceCount(),
		"bootstrapPub":      a.Reg.Publication(),
		"bootstrapLoadedAt": loaded,
		"bootstrapAge":      time.Since(loaded).Round(time.Second).String(),
		"ready":             a.Reg.ServiceCount() > 0,
	}); err != nil {
		slog.Error("status: encode error", "err", err)
	}
}
