package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/ilyakaznacheev/cleanenv"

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

// ─── CLI args ─────────────────────────────────────────────────────────────────

type Args struct {
	ConfigPath string
}

func ProcessArgs(cfg any) Args {
	var a Args

	f := flag.NewFlagSet("open-go-rdap", flag.ContinueOnError)
	f.StringVar(&a.ConfigPath, "c", "config.yaml", "Path to configuration file")

	fu := f.Usage
	f.Usage = func() {
		fu()
		envHelp, _ := cleanenv.GetDescription(cfg, nil)
		fmt.Fprintln(f.Output())
		fmt.Fprintln(f.Output(), envHelp)
	}

	f.Parse(os.Args[1:])

	return a
}

// ─── Entry point ──────────────────────────────────────────────────────────────

func main() {
	var cfg config.Config
	args := ProcessArgs(&cfg)

	// Read configuration from file and/or environment variables
	if _, err := os.Stat(args.ConfigPath); errors.Is(err, os.ErrNotExist) {
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			fmt.Println(err)
			os.Exit(2)
		}
	} else {
		if err := cleanenv.ReadConfig(args.ConfigPath, &cfg); err != nil {
			fmt.Println(err)
			os.Exit(2)
		}
	}

	// Main context for application lifecycle
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	debug := cfg.IsDebug()

	reg := bootstrap.New()
	reg.Debug = debug
	rdapCl := rdap.NewClient(reg)
	rdapCl.Debug = debug

	tmplFS, err := fs.Sub(templateFiles, "templates")
	if err != nil {
		log.Fatalf("templates embed: %v", err)
	}

	a := &handler.App{
		Reg:        reg,
		RdapCl:     rdapCl,
		TemplateFS: tmplFS,
		Debug:      debug,
	}

	a.InitTemplates()

	limiter := middleware.NewRateLimiter(ctx, cfg.Server.RateLimit)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.IndexHandler)
	mux.HandleFunc("GET /about", a.AboutHandler)
	mux.HandleFunc("GET /lookup", a.LookupHandler)
	mux.HandleFunc("GET /api/lookup", a.ApiHandler)
	mux.HandleFunc("GET /api/status", a.StatusHandler)

	staticSub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatalf("static embed: %v", err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	host := cfg.Server.Host
	port := strconv.Itoa(cfg.Server.Port)
	addr := host + ":" + port

	middleware.SetTrustedProxies(cfg.Server.TrustedProxies)

	srv := &http.Server{
		Addr: addr,
		Handler: middleware.Cors(cfg.Cors.Origin)(
			middleware.RateLimit(limiter)(
				middleware.Link()(mux),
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
		log.Printf("%s (%s)", appName, version)
		if host == "" {
			log.Printf("🌐  RDAP+WHOIS Lookup → http://localhost:%s", port)
		} else {
			log.Printf("🌐  RDAP+WHOIS Lookup → http://%s", addr)
		}
		log.Printf("    GET /                                    web interface")
		log.Printf("    GET /about                                about page")
		log.Printf("    GET /lookup?query=example.com             HTML result")
		log.Printf("    GET /lookup?query=8.8.8.8                 HTML result (IP)")
		log.Printf("    GET /lookup?query=AS15169                 HTML result (ASN)")
		log.Printf("    GET /api/lookup?query=...                 JSON result")
		log.Printf("    GET /api/status                           IANA bootstrap status")
		log.Printf("    Log level: %s", cfg.LogLevel)
		log.Printf("    Rate limit: %d req/min per IP", cfg.Server.RateLimit)
		if cfg.Cors.Origin != "" {
			log.Printf("    CORS: %s", cfg.Cors.Origin)
		} else {
			log.Printf("    CORS: disabled")
		}
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-done
	log.Println("Shutting down...")

	cancel() // Stop context-bound goroutines (rate limiter, etc.)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("Server stopped gracefully")
}
