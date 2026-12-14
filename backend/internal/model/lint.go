package model

var SupportedLanguages = map[string]bool{
	"go":         true,
	"typescript": true,
}

type LintRequest struct {
	Language string
	Code     string
}

type LintResponse struct {
	Language string
	Issue    []LintIssue
	Metadata LintMetadata
}

type LintIssue struct {
	Lines       string
	Explanation string
	Fix         string
}

type LintMetadata struct {
	Cached bool
	Mode   string
}

type ErrorResponse struct {
	Error string
}
