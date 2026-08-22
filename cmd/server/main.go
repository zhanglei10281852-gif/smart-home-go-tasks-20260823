package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zhanglei10281852-gif/smart-home-grid/internal/app"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/httpapi"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/worker"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := platform.LoadConfig()
	registry := app.NewRegistry(logger)
	jobs := worker.NewQueue(128)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	go jobs.Run(ctx, registry)
	server := &http.Server{Addr: cfg.Address, Handler: httpapi.New(registry, jobs, logger), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		_ = server.Shutdown(shutdownCtx)
	}()
	logger.Info("homegrid listening", "addr", cfg.Address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
