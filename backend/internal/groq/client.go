// Package groq provides an HTTP client for Groq's chat completions API.
package groq

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/teruyukii/code-linter/backend/internal/model"
	"github.com/teruyukii/code-linter/backend/internal/service"
)

const (
	defaultBaseURL   = "https://api.groq.com/openai/v1"
	temperature      = 0.1
	maxResponseBytes = 1 << 20 // 1 MiB
)

type Client struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

func NewClient(apiKey, model string) *Client {
	return &Client{
		apiKey:     apiKey,
		model:      model,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{},
	}
}

// Complete sends req to Groq's chat completions API and returns the raw text of the reply.
func (c *Client) Complete(ctx context.Context, req service.CompletionRequest) (string, error) {
	chatReq := chatRequest{
		Model:       c.model,
		Temperature: temperature,
		Messages: []message{
			{Role: "system", Content: req.SystemPrompt},
			{Role: "user", Content: req.UserPrompt},
		},
	}
	if req.Schema != nil {
		chatReq.ResponseFormat = &responseFormat{
			Type: "json_schema",
			JSONSchema: jsonSchema{
				Name:   req.SchemaName,
				Strict: true,
				Schema: req.Schema,
			},
		}
	}

	body, err := json.Marshal(chatReq)
	if err != nil {
		return "", fmt.Errorf("groq: encode request: %w", err)
	}

	out, err := c.send(ctx, body)
	if errors.Is(err, errJSONValidate) {
		out, err = c.send(ctx, body)
	}
	return out, err
}

var errJSONValidate = errors.New("groq: json_validate_failed")

func (c *Client) send(ctx context.Context, body []byte) (string, error) {
	// ctx carries the handler's deadline, so it cancels this call.
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("groq: build request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("groq request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return "", fmt.Errorf("groq: read response: %w", err)
	}

	// 429 rate limit, 498 Groq capacity exceeded, 503 overloaded
	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == 498 ||
		resp.StatusCode == http.StatusServiceUnavailable {
		return "", fmt.Errorf("%w: %w", model.ErrRateLimited, statusError(resp.StatusCode, data))
	}
	if resp.StatusCode != http.StatusOK {
		return "", statusError(resp.StatusCode, data)
	}

	var chatResp chatResponse
	if err := json.Unmarshal(data, &chatResp); err != nil {
		return "", fmt.Errorf("groq: decode response: %w", err)
	}
	if len(chatResp.Choices) == 0 {
		return "", errors.New("groq: response has no choices")
	}

	choice := chatResp.Choices[0]
	if choice.FinishReason == "length" {
		return "", errors.New("groq: response truncated (finish_reason=length)")
	}
	return choice.Message.Content, nil
}

func statusError(status int, body []byte) error {
	var errResp errorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error.Message != "" {
		e := errResp.Error
		if e.Code == "json_validate_failed" {
			return fmt.Errorf("%w: status %d: %s failed_generation_bytes=%d", errJSONValidate, status, e.Message, len(e.FailedGeneration))
		}
		return fmt.Errorf("groq: status %d: %s", status, e.Message)
	}
	return fmt.Errorf("groq: status %d", status)
}
