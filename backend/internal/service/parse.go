package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/teruyukii/code-linter/backend/internal/model"
)

type llmResult struct {
	Issues json.RawMessage `json:"issues"`
}

// parseIssues decodes the LLM's JSON reply into lint issues.
func parseIssues(raw string) (issues []model.LintIssue, dropped int, err error) {
	var res llmResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return nil, 0, err
	}
	if len(res.Issues) == 0 {
		return nil, 0, errors.New(`missing "issues" field`)
	}

	var parsed []model.LintIssue
	if err := json.Unmarshal(res.Issues, &parsed); err != nil {
		return nil, 0, fmt.Errorf(`decode "issues": %w`, err)
	}

	issues = make([]model.LintIssue, 0, len(parsed))
	for _, is := range parsed {
		is.Lines = strings.TrimSpace(is.Lines)
		is.Explanation = strings.TrimSpace(is.Explanation)

		if is.Lines == "" || is.Explanation == "" || strings.TrimSpace(is.Fix) == "" {
			dropped++
			continue
		}
		issues = append(issues, is)
	}
	return issues, dropped, nil
}
