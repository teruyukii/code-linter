package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/teruyukii/code-linter/backend/internal/config"
	"github.com/teruyukii/code-linter/backend/internal/handler"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.HandleHealthz)

	var h http.Handler = mux
	h = handler.CORS(cfg.AllowedOrigin, h)
	h = handler.Logger(logger, h)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.RequestTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		logger.Info("server starting",
			"port", cfg.Port,
			"model", cfg.GroqModel,
			"cache_ttl", cfg.CacheTTL.String(),
		)
		if err := srv.ListenAndServe(); err != nil {
			logger.Error("server crashed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
}
