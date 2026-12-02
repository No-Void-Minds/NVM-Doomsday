package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/landing/backend/internal/catalog"
	"github.com/No-Void-Minds/nvm-doomsday/landing/backend/internal/httpapi"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server berhenti dengan error", "err", err)
		os.Exit(1)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func run(log *slog.Logger) error {
	env := getenv("APP_ENV", "development")
	if env != "development" && env != "production" {
		return fmt.Errorf("APP_ENV harus development atau production, didapat %q", env)
	}
	addr := getenv("HTTP_ADDR", "127.0.0.1:8082")
	path := getenv("CATALOG_PATH", "data/catalog.json")

	// Katalog rusak menghentikan start, supaya salah ketik ketahuan saat deploy, bukan saat pengunjung mengklik.
	cat, err := catalog.Load(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	var proxies []string
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			proxies = append(proxies, p)
		}
	}
	router, err := httpapi.NewRouter(httpapi.Config{Env: env, TrustedProxies: proxies}, cat, log)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("server jalan", "addr", addr, "env", env, "produk", len(cat.Products))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info("mematikan server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
