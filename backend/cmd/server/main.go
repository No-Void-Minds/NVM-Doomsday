package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/config"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/eventcontent"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/httpapi"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server berhenti dengan error", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Gagal di awal kalau database tidak terjangkau, daripada server jalan tapi semua request error.
	pool, err := db.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	router, err := httpapi.NewRouter(cfg, httpapi.Deps{
		Log:           log,
		DB:            pool,
		Queries:       sqlc.New(pool),
		Registrations: registration.NewService(pool),
		Invites:       invite.NewService(pool),
		Content:       eventcontent.NewService(pool),
	})
	// Misalnya TRUSTED_PROXIES tidak valid. Tanpa cek ini server tetap jalan dengan router nil
	// dan setiap request panic.
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// Lebih longgar dari batas baca karena ekspor XLSX 200+ baris butuh waktu menulis.
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("server jalan", "addr", cfg.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	// Docker mengirim SIGTERM saat container dihentikan. Request yang sedang berjalan,
	// misalnya pendaftaran yang belum commit, diberi waktu selesai dulu.
	log.Info("mematikan server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
