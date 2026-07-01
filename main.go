package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"leblanc.io/open-go-base/appconf"
	"leblanc.io/open-go-base/i18n"
	"leblanc.io/open-go-base/logx"

	"rdap-lookup/internal/bootstrap"
	"rdap-lookup/internal/config"
	"rdap-lookup/internal/handler"
	"rdap-lookup/internal/middleware"
	"rdap-lookup/internal/rdap"
)

// ─── Version ──────────────────────────────────────────────────────────────────

var (
	version = "develop"
	appName = "OpenGoRdap"
)

// ─── Embedded assets ──────────────────────────────────────────────────────────

//go:embed static
var staticFiles embed.FS

//go:embed templates
var templateFiles embed.FS

//go:embed locales
var localeFiles embed.FS

// ─── Entry point ──────────────────────────────────────────────────────────────

func main() {
	var cfg config.Config
	appconf.MustLoad(&cfg, appconf.Options{Name: appName, Version: version})

	// Logger structuré partagé : devient le logger par défaut, dont héritent les
	// composants (rdap, bootstrap, handlers) via slog. Le niveau pilote l'ancien
	// comportement "debug".
	slog.SetDefault(logx.New(cfg.Log))

	reg := bootstrap.New()
	rdapCl := rdap.NewClient(reg)

	tmplFS, err := fs.Sub(templateFiles, "templates")
	if err != nil {
		slog.Error("templates embed", "err", err)
		os.Exit(1)
	}

	// Traductions embarquées (go:embed) : le binaire est autonome, aucun dossier
	// locales/ à déployer à côté. La langue par défaut sert de repli.
	bundle, err := i18n.NewFS(localeFiles, "locales", "en")
	if err != nil {
		slog.Error("i18n bundle", "err", err)
		os.Exit(1)
	}

	a := &handler.App{
		Reg:        reg,
		RdapCl:     rdapCl,
		I18n:       bundle,
		TemplateFS: tmplFS,
	}

	a.InitTemplates()

	rateLimit, err := middleware.NewRateLimiter(cfg.Server.RateLimit, cfg.Server.TrustedProxies, bundle)
	if err != nil {
		slog.Error("rate limiter", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.IndexHandler)
	mux.HandleFunc("GET /about", a.AboutHandler)
	mux.HandleFunc("GET /lookup", a.LookupHandler)
	mux.HandleFunc("GET /api/lookup", a.ApiHandler)
	mux.HandleFunc("GET /api/status", a.StatusHandler)

	staticSub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		slog.Error("static embed", "err", err)
		os.Exit(1)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	host := cfg.Server.Host
	port := strconv.Itoa(cfg.Server.Port)
	addr := host + ":" + port

	srv := &http.Server{
		Addr: addr,
		Handler: middleware.SecurityHeaders()(
			middleware.CORS(cfg.Cors.Origin)(
				rateLimit(
					middleware.Link()(mux),
				),
			),
		),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		// Bandeau de démarrage : sortie console toujours visible, indépendante du
		// niveau de log (ce n'est pas un évènement de log applicatif).
		fmt.Fprintf(os.Stderr, "%s (%s)\n", appName, version)
		if host == "" {
			fmt.Fprintf(os.Stderr, "🌐  RDAP+WHOIS Lookup → http://localhost:%s\n", port)
		} else {
			fmt.Fprintf(os.Stderr, "🌐  RDAP+WHOIS Lookup → http://%s\n", addr)
		}
		fmt.Fprintln(os.Stderr, "    GET /                                    web interface")
		fmt.Fprintln(os.Stderr, "    GET /about                                about page")
		fmt.Fprintln(os.Stderr, "    GET /lookup?query=example.com             HTML result")
		fmt.Fprintln(os.Stderr, "    GET /lookup?query=8.8.8.8                 HTML result (IP)")
		fmt.Fprintln(os.Stderr, "    GET /lookup?query=AS15169                 HTML result (ASN)")
		fmt.Fprintln(os.Stderr, "    GET /api/lookup?query=...                 JSON result")
		fmt.Fprintln(os.Stderr, "    GET /api/status                           IANA bootstrap status")
		fmt.Fprintf(os.Stderr, "    Log level: %s\n", cfg.Log.Level)
		fmt.Fprintf(os.Stderr, "    Rate limit: %d req/min per IP\n", cfg.Server.RateLimit)
		if cfg.Cors.Origin != "" {
			fmt.Fprintf(os.Stderr, "    CORS: %s\n", cfg.Cors.Origin)
		} else {
			fmt.Fprintln(os.Stderr, "    CORS: disabled")
		}
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-done
	fmt.Fprintln(os.Stderr, "Shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown failed", "err", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "Server stopped gracefully")
}
