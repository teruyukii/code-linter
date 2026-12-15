// API contract for POST /lint.
// Mirrors backend/internal/model
export const LANGUAGES = ["go", "typescript"] as const;

export type Language = (typeof LANGUAGES)[number];

export type LintRequest = {
  language: Language;
  code: string;
};

export type LintIssue = {
  lines: string;
  explanation: string;
  fix: string;
};

export type LintMetadata = {
  cached: boolean;
  model: string;
};

export type LintResponse = {
  language: Language;
  issues: LintIssue[];
  metadata: LintMetadata;
};

export type ErrorResponse = {
  error: string;
};
