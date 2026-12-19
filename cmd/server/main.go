package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/avent/market-data/internal/application"
	"github.com/avent/market-data/internal/cache"
	"github.com/avent/market-data/internal/config"
	"github.com/avent/market-data/internal/observability"
	"github.com/avent/market-data/internal/provider"
	"github.com/avent/market-data/internal/provider/sci"
	"github.com/avent/market-data/internal/provider/tgju"
	"github.com/avent/market-data/internal/provider/tsetmc"
	"github.com/avent/market-data/internal/provider/worldbank"
	"github.com/avent/market-data/internal/provider/yahoo"
	"github.com/avent/market-data/internal/registry"
	httptransport "github.com/avent/market-data/internal/transport/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "err", err)
		os.Exit(1)
	}

	log := newLogger(cfg.LogLevel)
	slog.SetDefault(log)
	if len(cfg.APIKeys) == 0 {
		log.Warn("API key authentication is disabled")
	} else {
		log.Info("API key authentication enabled", "keys", len(cfg.APIKeys))
	}

	reg := prometheus.NewRegistry()
	metrics := observability.NewMetrics(reg)

	assets, err := registry.New(registry.DefaultAssets())
	if err != nil {
		log.Error("failed to load asset registry", "err", err)
		os.Exit(1)
	}

	tgjuClient, err := tgju.NewClient(tgju.ClientConfig{
		BaseURL:     cfg.TGJUBaseURL,
		Timeout:     cfg.TGJUTimeout,
		MaxRetries:  cfg.TGJUMaxRetries,
		Backoff:     cfg.TGJURetryBackoff,
		MinInterval: cfg.TGJUMinInterval,
	})
	if err != nil {
		log.Error("failed to create tgju client", "err", err)
		os.Exit(1)
	}

	tsetmcClient, err := tsetmc.NewClient(tsetmc.ClientConfig{
		BaseURL:     cfg.TSETMCBaseURL,
		Timeout:     cfg.TSETMCTimeout,
		MaxRetries:  cfg.TSETMCMaxRetries,
		Backoff:     cfg.TSETMCRetryBackoff,
		MinInterval: cfg.TSETMCMinInterval,
	})
	if err != nil {
		log.Error("failed to create tsetmc client", "err", err)
		os.Exit(1)
	}

	yahooClient, err := yahoo.NewClient(yahoo.ClientConfig{
		BaseURL:     cfg.YahooBaseURL,
		Timeout:     cfg.YahooTimeout,
		MaxRetries:  cfg.YahooMaxRetries,
		Backoff:     cfg.YahooRetryBackoff,
		MinInterval: cfg.YahooMinInterval,
	})
	if err != nil {
		log.Error("failed to create yahoo client", "err", err)
		os.Exit(1)
	}

	prov, err := provider.NewRouter(
		tgju.NewProvider(tgjuClient, metrics),
		tsetmc.NewProvider(tsetmcClient, metrics),
		yahoo.NewProvider(yahooClient, metrics),
	)
	if err != nil {
		log.Error("failed to create provider router", "err", err)
		os.Exit(1)
	}
	priceCache := cache.NewTTL(cfg.CacheTTL)
	svc := application.NewService(assets, prov, priceCache, cfg.CacheTTL, cfg.CacheMaxStale, metrics, log)
	svc.SetInflation(sci.NewClient(), worldbank.NewClient())
	mw := httptransport.NewMiddleware(cfg.APIKeys, cfg.MaxRequestBodyBytes, cfg.RateLimitRPS, cfg.RateLimitBurst, metrics, log)
	handler := httptransport.NewServer(svc, mw, metrics, reg, log).Handler()

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go svc.RunRefreshLoop(ctx, cfg.RefreshInterval, cfg.RefreshTimeout)

	errCh := make(chan error, 1)
	go func() {
		log.Info("market data provider listening", "addr", cfg.HTTPAddr, "refresh_interval", cfg.RefreshInterval.String())
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Error("server failed", "err", err)
			os.Exit(1)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
}

func newLogger(level string) *slog.Logger {
	var lv slog.Level
	switch level {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lv}))
}
