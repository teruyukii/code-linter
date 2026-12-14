package service

import (
	"fmt"
	"strings"
)

// numberLines prefixes each line with its 1-based line number ("N| ")
// so the LLM can reference exact lines in its response.
func numberLines(code string) string {
	code = strings.ReplaceAll(code, "\r\n", "\n")
	code = strings.TrimSuffix(code, "\n")

	var b strings.Builder
	for i, line := range strings.Split(code, "\n") {
		fmt.Fprintf(&b, "%d| %s\n", i+1, line)
	}
	return b.String()
}
