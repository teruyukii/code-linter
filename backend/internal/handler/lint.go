package handler

import (
	"context"
	"log/slog"
	"time"

	"github.com/teruyukii/code-linter/backend/internal/model"
)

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
