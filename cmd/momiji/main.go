// Command momiji runs the Momiji HTTP application server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vulpeculaconst/momiji/internal/config"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/smoke"
)

var _ server.HealthChecker = (*db.DB)(nil)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "momiji: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, err := config.Load(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := newLogger(cfg)
	slog.SetDefault(logger)

	database, err := db.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := database.Close(); closeErr != nil {
			logger.Error("close database", slog.Any("error", closeErr))
		}
	}()

	if err := database.Migrate(ctx); err != nil {
		return err
	}

	var spaHandler http.Handler
	if cfg.StaticDir != "" {
		spaHandler = server.NewSPAHandler(os.DirFS(cfg.StaticDir), server.SPAOptions{DisableCache: true})
	} else {
		spaHandler, err = server.NewEmbeddedSPAHandler()
		if err != nil {
			return err
		}
	}

	smokeHandler := smoke.NewHandler(smoke.NewService(database), logger)
	handler, err := server.NewServer(server.Options{
		TrustedOrigins: cfg.TrustedOrigins,
		Health:         database,
		SPA:            spaHandler,
		ExposeOpenAPI:  cfg.ExposeOpenAPI,
		Logger:         logger,
		RegisterAPI:    smokeHandler.Register,
	})
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting http server",
			slog.String("addr", cfg.Addr),
			slog.String("log_format", cfg.LogFormat),
		)
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case serveErr, ok := <-errCh:
		if ok && serveErr != nil {
			return fmt.Errorf("http server: %w", serveErr)
		}
		return nil
	case <-ctx.Done():
		stop()
		logger.Info("shutting down http server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
			_ = srv.Close()
			return fmt.Errorf("shutdown http server: %w", shutdownErr)
		}
		if serveErr, ok := <-errCh; ok && serveErr != nil {
			return fmt.Errorf("http server: %w", serveErr)
		}
		return nil
	}
}

func newLogger(cfg config.Config) *slog.Logger {
	var level slog.Level
	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}
	if cfg.LogFormat == "text" {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}
