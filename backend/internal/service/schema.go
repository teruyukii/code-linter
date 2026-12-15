package service

import "encoding/json"

const lintResultSchemaName = "lint_result"

// must match model.LintIssue json tags.
// strict mode needs every property in required and additionalProperties false on every object.
// ref https://console.groq.com/docs/structured-outputs
var lintResultSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "issues": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "lines":       {"type": "string"},
          "explanation": {"type": "string"},
          "fix":         {"type": "string"}
        },
        "required": ["lines", "explanation", "fix"],
        "additionalProperties": false
      }
    }
  },
  "required": ["issues"],
  "additionalProperties": false
}`)
