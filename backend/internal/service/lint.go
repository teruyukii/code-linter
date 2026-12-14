package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/teruyukii/code-linter/backend/internal/model"
)

const maxCodeBytes = 20_000

type CompletionRequest struct {
	SystemPrompt string
	UserPrompt   string
	SchemaName   string
	Schema       json.RawMessage
}

type LLM interface {
	Complete(ctx context.Context, req CompletionRequest) (string, error)
}

type LintService struct {
	llm       LLM
	modelName string
	logger    *slog.Logger
}

func NewLintService(llm LLM, modelName string, logger *slog.Logger) *LintService {
	if logger == nil {
		logger = slog.Default()
	}
	return &LintService{
		llm:       llm,
		modelName: modelName,
		logger:    logger,
	}
}

func (s *LintService) Lint(ctx context.Context, req model.LintRequest) (model.LintResponse, error) {
	lang, code, err := validate(req)
	if err != nil {
		return model.LintResponse{}, err
	}
	_, _ = lang, code

	return model.LintResponse{}, nil
}

func validate(req model.LintRequest) (lang, code string, err error) {
	lang = strings.ToLower(strings.TrimSpace(req.Language))
	if lang == "" {
		return "", "", fmt.Errorf("%w: language is required", model.ErrInvalidInput)
	}
	if !model.SupportedLanguages[lang] {
		return "", "", fmt.Errorf("%w: unsupported language %q", model.ErrInvalidInput, req.Language)
	}

	if strings.TrimSpace(req.Code) == "" {
		return "", "", fmt.Errorf("%w: code is required", model.ErrInvalidInput)
	}
	if len(req.Code) > maxCodeBytes {
		return "", "", fmt.Errorf("%w: code exceeds %d bytes", model.ErrInvalidInput, maxCodeBytes)
	}

	return lang, req.Code, nil
}
