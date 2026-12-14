package handler

import (
	"context"
	"encoding/json"
	"fmt"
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

func (h *LintHandler) HandleLint(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var req model.LintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{
			Error: "Invalid JSON request body",
		})
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	res, err := h.linter.Lint(ctx, req)
	if err != nil {
		// TODO: handle error
		fmt.Errorf("error: %v", err)
	}
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
