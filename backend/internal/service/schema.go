package service

import "encoding/json"

const lintResultSchemaName = "lint_result"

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
