// Command server runs the calculator REST API.
//
// Configuration (environment variables):
//
//	PORT                 port to listen on (default 8080)
//	CORS_ALLOWED_ORIGIN  browser origin allowed to call the API (default http://localhost:5173)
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

	"calculator/backend/internal/httpapi"
)

const (
	defaultPort          = "8080"
	defaultAllowedOrigin = "http://localhost:5173"
	shutdownTimeout      = 5 * time.Second
)

type config struct {
	Port          string
	AllowedOrigin string
}

// loadConfig takes getenv as a parameter (os.Getenv in production) so tests
// can pass a fake environment without touching real process state.
func loadConfig(getenv func(string) string) config {
	cfg := config{Port: getenv("PORT"), AllowedOrigin: getenv("CORS_ALLOWED_ORIGIN")}
	if cfg.Port == "" {
		cfg.Port = defaultPort
	}
	if cfg.AllowedOrigin == "" {
		cfg.AllowedOrigin = defaultAllowedOrigin
	}
	return cfg
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := loadConfig(os.Getenv)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cfg, logger); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run starts the server and blocks until ctx is cancelled (Ctrl+C or SIGTERM
// from Docker), then shuts down gracefully, letting in-flight requests finish.
func run(ctx context.Context, cfg config, logger *slog.Logger) error {
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewHandler(cfg.AllowedOrigin, logger),
		ReadHeaderTimeout: 5 * time.Second, // guards against slow-header (Slowloris) clients
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server listening", "addr", srv.Addr, "allowed_origin", cfg.AllowedOrigin)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
