// Package service implements code linting orchestration, prompt construction,
// response parsing, and result caching.
package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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

// LLM only returns text. prompts and parsing stay in the service so the client
// has no lint logic.
type LLM interface {
	Complete(ctx context.Context, req CompletionRequest) (string, error)
}

var ErrRateLimited = errors.New("llm rate limited")

type rateLimitedError struct{ err error }

func (e rateLimitedError) Error() string   { return e.err.Error() }
func (e rateLimitedError) Unwrap() []error { return []error{model.ErrRateLimited, e.err} }

type Cache interface {
	Get(key string) (model.LintResponse, bool)
	Set(key string, value model.LintResponse)
}

type LintService struct {
	llm       LLM
	cache     Cache
	modelName string
	logger    *slog.Logger
}

func NewLintService(llm LLM, cache Cache, modelName string, logger *slog.Logger) *LintService {
	if logger == nil {
		logger = slog.Default()
	}
	return &LintService{
		llm:       llm,
		cache:     cache,
		modelName: modelName,
		logger:    logger,
	}
}

func (s *LintService) Lint(ctx context.Context, req model.LintRequest) (model.LintResponse, error) {
	lang, code, err := validate(req)
	if err != nil {
		return model.LintResponse{}, err
	}

	key := cacheKey(lang, code)
	if s.cache != nil {
		if res, ok := s.cache.Get(key); ok {
			res.Metadata.Cached = true
			return res, nil
		}
	}

	raw, err := s.llm.Complete(ctx, buildPrompts(lang, code))
	if err != nil {
		if errors.Is(err, ErrRateLimited) {
			err = rateLimitedError{err}
		}
		return model.LintResponse{}, fmt.Errorf("llm completion: %w", err)
	}

	issues, dropped, err := parseIssues(raw)
	if err != nil {
		s.logger.Error("unparseable llm response", "error", err, "response_bytes", len(raw))
		return model.LintResponse{}, fmt.Errorf("parse llm response: %w", err)
	}
	if dropped > 0 {
		s.logger.Warn("dropped incomplete issues from llm response", "dropped", dropped)
	}

	res := model.LintResponse{
		Language: lang,
		Issues:   issues,
		Metadata: model.LintMetadata{Model: s.modelName},
	}
	if s.cache != nil {
		s.cache.Set(key, res)
	}
	return res, nil
}

func validate(req model.LintRequest) (lang, code string, err error) {
	lang = strings.ToLower(strings.TrimSpace(req.Language))
	if lang == "" {
		return "", "", model.NewInputError("Language is required")
	}
	if !model.SupportedLanguages[lang] {
		return "", "", model.NewInputError(fmt.Sprintf("Unsupported language %q", req.Language))
	}

	if strings.TrimSpace(req.Code) == "" {
		return "", "", model.NewInputError("Code is required")
	}
	if len(req.Code) > maxCodeBytes {
		return "", "", model.NewInputError(fmt.Sprintf("Code exceeds %d bytes", maxCodeBytes))
	}

	return lang, req.Code, nil
}

func cacheKey(lang, code string) string {
	sum := sha256.Sum256([]byte(lang + "\x00" + code))
	return hex.EncodeToString(sum[:])
}
