import { API_URL } from "@/lib/config";
import {
  type ErrorResponse,
  LANGUAGES,
  type LintRequest,
  type LintResponse,
} from "@/types/lint";

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

// Call POST /lint.
export async function lint(
  req: LintRequest,
  signal?: AbortSignal,
): Promise<LintResponse> {
  let res: Response;
  try {
    res = await fetch(`${API_URL}/lint`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(req),
      signal,
    });
  } catch (err) {
    if (signal?.aborted) throw err;
    throw new ApiError(
      0,
      "Couldn't reach the server. Check your connection and try again.",
    );
  }

  const body: unknown = await res.json().catch(() => null);

  if (!res.ok) {
    throw new ApiError(
      res.status,
      errorMessage(body) ?? `Request failed (${res.status})`,
    );
  }

  if (!isLintResponse(body)) {
    throw new ApiError(
      res.status,
      "Got an unexpected response from the server. Please try again.",
    );
  }
  return body;
}

function errorMessage(body: unknown): string | undefined {
  if (typeof body === "object" && body !== null && "error" in body) {
    const { error } = body as ErrorResponse;
    if (typeof error === "string" && error !== "") return error;
  }
  return undefined;
}

function isLintResponse(body: unknown): body is LintResponse {
  return (
    typeof body === "object" &&
    body !== null &&
    "language" in body &&
    (LANGUAGES as readonly unknown[]).includes(body.language) &&
    "issues" in body &&
    Array.isArray(body.issues) &&
    "metadata" in body &&
    typeof body.metadata === "object" &&
    body.metadata !== null
  );
}
