# Architecture

## Overview

This repository contains frontend in react and backend in golang. A React frontend talks to a Go API, which wraps Groq's chat completions endpoint and caches successful results in memory.

```mermaid
flowchart LR
    subgraph browser["Browser (React)"]
        input["InputPanel"] --> store["Zustand Store"]
        store --> output["OutputPanel"]
        store <--> api["lib/api.ts (fetch)"]
    end

    subgraph backend["Go API (net/http)"]
        mw["Middleware (Logger -> CORS)"] --> handler["handler (HTTP)"]
        handler --> service["service (business logic)"]
        service <--> cache[("In-memory Cache")]
        service --> groqClient["groq client"]
    end

    groq["Groq API (Chat Completions)"]

    api -- "POST /lint" --> mw
    groqClient -- "HTTPS" --> groq
    groq -- "Strict JSON" --> groqClient
    handler -- "JSON" --> api
```

## Tech stack

### Backend

| Tech       | What it's for                                                                 |
| ---------- | ----------------------------------------------------------------------------- |
| Go         | API server                                                                    |
| `net/http` | HTTP server, routing (`GET /healthz`, `POST /lint`), and outbound Groq client |
| `log/slog` | Structured key/value logs to stdout                                           |
| `godotenv` | Loads `backend/.env` locally                                                  |
| Groq API   | LLM inference with strict JSON schema support                                 |

### Frontend

| Tech                     | What it's for                                                               |
| ------------------------ | --------------------------------------------------------------------------- |
| React Vite + TypeScript  | UI and compile-time checks around the API contract and store                |
| Zustand                  | One tiny store for editor state, lint status, and the async `lint()` action |
| `@uiw/react-codemirror`  | Syntax-highlighted editor for Go/TypeScript input and read-only snippets    |
| Tailwind CSS + shadcn/ui | Styling and UI Components                                                   |
| pnpm + ESLint            | Package management and linting tool                                         |

## Request Lifecycle

Here's the full journey of a single `POST /lint` request

```mermaid
sequenceDiagram
    actor User
    participant UI as InputPanel / OutputPanel
    participant Store as Zustand Store
    participant API as Go Handler & Middleware
    participant Service as LintService
    participant Cache as In-Memory Cache
    participant Groq as Groq API

    User->>UI: Clicks "Lint"
    UI->>Store: lint()
    Store->>Store: Abort any in-flight request, set status="loading"
    Store->>API: POST /lint { language, code }
    API->>API: Logger -> CORS -> 64 KiB cap -> JSON decode -> 15s ctx timeout
    API->>Service: Lint(ctx, req)
    Service->>Service: Validate & normalize language, check <= 20,000 bytes
    Service->>Cache: Get(sha256(lang + "\x00" + code))

    alt Cache hit
        Cache-->>Service: Cached LintResponse
        Service-->>API: Response (metadata.cached = true)
    else Cache miss
        Service->>Service: Build system/user prompts + line numbers + JSON schema
        Service->>Groq: POST /chat/completions (temp 0.1, strict schema)
        Note over Service,Groq: Retries once on json_validate_failed
        Groq-->>Service: Raw JSON text
        Service->>Service: parseIssues() & drop incomplete items
        Service->>Cache: Set(key, response)
        Service-->>API: Response (metadata.cached = false)
    end

    API-->>Store: 200 JSON (or mapped 4xx/5xx error)
    Note over Store,API: lib/api.ts checks the shape (isLintResponse) before the store sees it
    Store->>Store: status="success" / "error"
    Store-->>UI: Render IssueCards, empty state, or error Alert
```

1. Clicking **Lint** calls `lint()` in the Zustand store, aborts any in-flight request, and shows a loading state.
2. `lib/api.ts` sends `POST /lint` with `{ language, code }`.
3. Middleware logs the request and handles CORS headers.
4. `handler/lint.go` caps the body at 64 KiB, decodes the JSON, and sets a 15s context timeout.
5. `service/lint.go` validates the language and code (max 20,000 bytes), then checks the in-memory cache.
6. If cache miss, it numbers the lines, builds the prompt + strict JSON schema, and calls Groq.
7. The service parses the reply, drops any blank issues, caches the result, and returns `200 OK`.
8. `lib/api.ts` checks the response shape, then the store updates and the UI renders the issue cards, an empty state, or an error alert.

## Backend Structure

### Packages

| Package            | What it owns                                                                                              |
| ------------------ | --------------------------------------------------------------------------------------------------------- |
| `cmd/api`          | Entry point: loads config, wires concrete types, starts `http.Server`                                     |
| `internal/config`  | Config management, Loads `.env`                                                                           |
| `internal/handler` | HTTP layer: `POST /lint`, `GET /healthz`, body limit, context timeout, `Logger` & `CORS` middleware       |
| `internal/service` | Core business logic: input validation, prompt building, JSON schema, response parsing, cache lookups      |
| `internal/groq`    | HTTP client for Groq's API (auth, strict schema payload, single retry, error detection)                   |
| `internal/cache`   | In-memory TTL cache with max-size eviction                                                                |
| `internal/model`   | Shared request/response structs, `SupportedLanguages`, and domain errors (`InputError`, `ErrRateLimited`) |

### Layers and dependencies

The backend is layered: handler >> service >> groq/cache. Each layer depends on a small interface defined by the layer that uses it, and only `cmd/api/main.go` wires the concrete types together.

```mermaid
flowchart LR
    handler -- "handler.Linter" --> service
    service -- "service.LLM" --> groq
    service -- "service.Cache" --> cache
```

| Layer     | Knows about                                       |
| --------- | ------------------------------------------------- |
| `handler` | HTTP, JSON, status codes, timeouts, CORS          |
| `service` | Validation, prompts, schema, parsing, caching     |
| `groq`    | Groq HTTP API, auth, `json_validate_failed` retry |
| `cache`   | Key-values, TTL, eviction                         |

### Error handling

`service` classifies what failed using domain errors in `model`, and `handler/lint.go` (`handleLintError`) decides the HTTP status code. Every error comes back as `{"error": "<message>"}`:

| Failure                                                       | HTTP Status | Response to client                                                        |
| ------------------------------------------------------------- | ----------- | ------------------------------------------------------------------------- |
| Body exceeds 64 KiB                                           | `413`       | `Your code exceeds the 20 KB limit. Try linting a smaller snippet.`       |
| Malformed JSON                                                | `400`       | `Invalid JSON request body`                                               |
| Validation (`model.InputError`)                               | `400`       | Specific message (e.g. `Code is required`, `Unsupported language "rust"`) |
| Groq 429/498/503 (`model.ErrRateLimited`)                     | `503`       | `The service is temporarily busy. Wait a moment and try again.`           |
| Context timeout (`context.DeadlineExceeded`)                  | `504`       | `The review took too long. Try a smaller snippet or try again.`           |
| Client disconnected (`context.Canceled`)                      | `499`       | No body. The client is gone, so the status only shows up in the logs      |
| Anything else (other Groq 4xx/5xx, truncated reply, bad JSON) | `502`       | `Something went wrong while analyzing your code. Please try again.`       |

The frontend shows the backend's `error` text as is. `lib/api.ts` only uses its own message when the server can't be reached or the response has the wrong shape.

### Timeouts & limits

| Guardrail                 | Value                     | Where             | Why                                                            |
| ------------------------- | ------------------------- | ----------------- | -------------------------------------------------------------- |
| Request body cap          | `64 KiB`                  | `handler/lint.go` | Keeps huge payloads from hitting JSON decode                   |
| Code size cap             | `20,000 bytes`            | `service/lint.go` | Bounds token usage, latency, and cost                          |
| Groq response cap         | `1 MiB`                   | `groq/client.go`  | Avoids reading an unbounded upstream body                      |
| Lint context deadline     | `REQUEST_TIMEOUT` (`15s`) | `handler/lint.go` | Single source of truth for request latency; propagates to Groq |
| Server read header / read | `5s` / `10s`              | `cmd/api/main.go` | Prevents slow clients from tying up sockets                    |
| Server write timeout      | `REQUEST_TIMEOUT + 5s`    | `cmd/api/main.go` | Gives the handler room to flush a `504`                        |
| Server idle timeout       | `60s`                     | `cmd/api/main.go` | Closes idle keep-alive connections                             |
| Shutdown timeout          | `10s`                     | `cmd/api/main.go` | Caps how long graceful shutdown waits                          |

## Frontend Structure

### Component structure

The UI is a single page split into two columns (`InputPanel` on the left, `OutputPanel` on the right).

```mermaid
flowchart TD
    App --> InputPanel["InputPanel (language select, Lint button)"]
    App --> OutputPanel["OutputPanel (Cached badge + status views)"]
    InputPanel --> EditorIn["CodeEditor (editable)"]
    OutputPanel --> IssueCard["IssueCard"]
    IssueCard --> EditorFix["CodeEditor (read-only)"]

    InputPanel -. "reads & calls actions" .-> Store["stores/lint-store.ts"]
    OutputPanel -. "reads via selectors" .-> Store
    Store --> ApiClient["lib/api.ts (POST /lint)"]
```

- `src/components/lint/` holds the app-specific components (`InputPanel`, `OutputPanel`, `IssueCard`).
- `src/components/ui/` holds shadcn/ui components.
- `src/components/code-editor.tsx` wraps CodeMirror once and gets reused in two places: editable in `InputPanel`, and read-only in `IssueCard` with `firstLineNumber`.

### State management and request cancellation

All shared state lives in `src/stores/lint-store.ts`:

- **State:** `language`, `code`, `status` (`"idle" | "loading" | "success" | "error"`), `result`, and `error`.
- **Single status union:** Using one `status` field instead of separate `isLoading`/`hasError` flags guarantees `OutputPanel` only renders one clean state at a time.
- **Cancellation:** A module-level `AbortController` (kept outside reactive state since nothing renders it) aborts any pending request whenever you click **Lint** again, switch languages, or edit the code.
  - Aborting cancels the browser `fetch`, which cancels `r.Context()` on the Go backend and stops the Groq call too.
  - Editing code or switching languages clears the old `result`.
- **Selectors:** Components subscribe with selectors like `useLintStore((s) => s.status)` so typing in the editor doesn't re-render unrelated parts of the UI.

### API Contract

The TypeScript types in `frontend/src/types/lint.ts` mirror the Go structs in `backend/internal/model/lint.go`. For the request and response shapes, see the [API reference](../README.md#api) in the root README.
