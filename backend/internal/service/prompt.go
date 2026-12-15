package service

import (
	"fmt"
	"strings"
)

type languageSpec struct {
	displayName string
	guidance    string
}

// keys must match model.SupportedLanguages. validate() runs before buildPrompts
// so the lookup never misses.
var languageSpecs = map[string]languageSpec{
	"go":         {displayName: "Go", guidance: goGuidance},
	"typescript": {displayName: "TypeScript", guidance: typescriptGuidance},
}

func buildPrompts(lang, code string) CompletionRequest {
	spec := languageSpecs[lang]
	return CompletionRequest{
		SystemPrompt: universalGuidance + "\n\n" + taskBoundaries + "\n\n" + spec.guidance,
		UserPrompt:   "Language: " + spec.displayName + "\n\nNumbered source:\n" + numberLines(code),
		SchemaName:   lintResultSchemaName,
		Schema:       lintResultSchema,
	}
}

// numberLines prefixes each line with its 1-based line number ("N| ")
// so the LLM can reference exact lines in its response.
func numberLines(code string) string {
	code = strings.ReplaceAll(code, "\r\n", "\n")
	// drop only one trailing \n. extra blank lines at the end are real lines in the editor
	code = strings.TrimSuffix(code, "\n")

	var b strings.Builder
	for i, line := range strings.Split(code, "\n") {
		fmt.Fprintf(&b, "%d| %s\n", i+1, line)
	}
	return b.String()
}
