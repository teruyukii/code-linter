// Package model defines domain types, API payloads, and shared error types.
package model

var SupportedLanguages = map[string]bool{
	"go":         true,
	"typescript": true,
}

type LintRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type LintResponse struct {
	Language string       `json:"language"`
	Issues   []LintIssue  `json:"issues"`
	Metadata LintMetadata `json:"metadata"`
}

type LintIssue struct {
	Lines       string `json:"lines"`
	Explanation string `json:"explanation"`
	Fix         string `json:"fix"`
}

type LintMetadata struct {
	Cached bool   `json:"cached"`
	Model  string `json:"model"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
