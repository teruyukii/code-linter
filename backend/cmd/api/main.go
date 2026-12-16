// Command api runs the HTTP server for the code-linter backend.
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

	"github.com/teruyukii/code-linter/backend/internal/cache"
	"github.com/teruyukii/code-linter/backend/internal/config"
	"github.com/teruyukii/code-linter/backend/internal/groq"
	"github.com/teruyukii/code-linter/backend/internal/handler"
	"github.com/teruyukii/code-linter/backend/internal/model"
	"github.com/teruyukii/code-linter/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	llm := groq.NewClient(cfg.GroqAPIKey, cfg.GroqModel)
	lintCache := cache.New[model.LintResponse](cfg.CacheTTL, cfg.CacheMaxItems)
	svc := service.NewLintService(llm, lintCache, cfg.GroqModel, logger)
	lintHandler := handler.NewLintHandler(svc, cfg.RequestTimeout, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.HandleHealthz)
	mux.HandleFunc("POST /lint", lintHandler.HandleLint)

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
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server crashed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
