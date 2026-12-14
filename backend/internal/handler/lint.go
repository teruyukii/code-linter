package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/teruyukii/code-linter/backend/internal/model"
)

const maxRequestBodyBytes = 64 << 10 // 64 KiB

type Linter interface {
	Lint(ctx context.Context, req model.LintRequest) (model.LintResponse, error)
}

type LintHandler struct {
	linter  Linter
	timeout time.Duration
	logger  *slog.Logger
}

func NewLintHandler(linter Linter, timeout time.Duration, logger *slog.Logger) *LintHandler {
	return &LintHandler{
		linter:  linter,
		timeout: timeout,
		logger:  logger,
	}
}

func (h *LintHandler) HandleLint(w http.ResponseWriter, r *http.Request)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
