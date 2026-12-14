package service

import (
	"context"
	"log/slog"

	"github.com/teruyukii/code-linter/backend/internal/model"
)

type LLM interface {
	Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

type LintService struct {
	complete  LLM
	modelName string
	logger    *slog.Logger
}

func NewLintService(complete LLM, modelName string, logger *slog.Logger) *LintService {
	return &LintService{
		complete:  complete,
		modelName: modelName,
		logger:    logger,
	}
}

func (s *LintService) Lint(ctx context.Context, req model.LintRequest) (model.LintResponse, error) {
	return model.LintResponse{}, nil
}
