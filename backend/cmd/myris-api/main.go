// Command myris-api is the MyriS backend: a small JSON API over SQLite.
//
// It is configured through the environment only (see .env.example) and
// listens on a unix socket or a loopback address. A reverse proxy or tunnel
// on the same host carries public traffic to it.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Takizawa747/MyriS/backend/internal/config"
	"github.com/Takizawa747/MyriS/backend/internal/httpapi"
	"github.com/Takizawa747/MyriS/backend/internal/store"
)

// version is set at build time: -ldflags "-X main.version=...".
var version = "dev"

// shutdownTimeout is how long in-flight requests get to finish after
// SIGINT or SIGTERM.
const shutdownTimeout = 10 * time.Second

func main() {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "myris-api: invalid configuration:\n%v\n", err)
		os.Exit(2)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// After the first signal, restore the default handling so that a second
	// one stops the process at once.
	context.AfterFunc(ctx, stop)

	if err := run(ctx, cfg, logger); err != nil {
		logger.Error("myris-api stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

// run serves the API until ctx is done, then shuts down gracefully.
func run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	logger.Info("starting", slog.String("version", version), slog.String("listen", cfg.Listen.String()))

	st, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() {
		if err := st.Close(); err != nil {
			logger.Error("close database", slog.String("error", err.Error()))
		}
	}()
	schema, err := st.SchemaVersion(ctx)
	if err != nil {
		return err
	}
	logger.Info("database ready", slog.String("path", cfg.DBPath), slog.Int("schema_version", schema))

	ln, err := listen(cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.Listen, err)
	}
	srv := newServer(httpapi.New(httpapi.Options{Version: version, Logger: logger, DB: st}), logger)

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	logger.Info("listening", slog.String("address", cfg.Listen.String()))

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down", slog.String("timeout", shutdownTimeout.String()))
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	// Shutdown closes the listener (which removes a unix socket file) and
	// waits for in-flight requests; the database closes after that.
	if err := srv.Shutdown(shutdownCtx); err != nil {
		srv.Close()
		return fmt.Errorf("requests still running after %s: %w", shutdownTimeout, err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	logger.Info("stopped")
	return nil
}

// newServer returns the HTTP server with its limits set.
func newServer(h http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		// Send "OPTIONS *" through the API handler like any other request.
		DisableGeneralOptionsHandler: true,
		ErrorLog:                     slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
}
