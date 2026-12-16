// Package handler provides HTTP handlers and middleware for the lint API.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/teruyukii/code-linter/backend/internal/model"
)

const (
	maxRequestBodyBytes       = 64 << 10 // 64 KiB
	statusClientClosedRequest = 499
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

func (h *LintHandler) HandleLint(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var req model.LintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "Your code exceeds the 20 KB limit. Try linting a smaller snippet.")
			return
		}
		writeError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	res, err := h.linter.Lint(ctx, req)
	if err != nil {
		h.handleLintError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *LintHandler) handleLintError(w http.ResponseWriter, err error) {
	var inputErr *model.InputError
	switch {
	case errors.As(err, &inputErr):
		writeError(w, http.StatusBadRequest, inputErr.Message)
	case errors.Is(err, model.ErrRateLimited):
		h.logger.Warn("lint rate limited", "error", err)
		writeError(w, http.StatusServiceUnavailable, "The service is temporarily busy. Wait a moment and try again.")
	case errors.Is(err, context.DeadlineExceeded):
		h.logger.Warn("lint timed out", "error", err)
		writeError(w, http.StatusGatewayTimeout, "The review took too long. Try a smaller snippet or try again.")
	case errors.Is(err, context.Canceled):
		h.logger.Info("lint canceled by client", "error", err)
		w.WriteHeader(statusClientClosedRequest)
	default:
		h.logger.Error("lint failed", "error", err)
		writeError(w, http.StatusBadGateway, "Something went wrong while analyzing your code. Please try again.")
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, model.ErrorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
