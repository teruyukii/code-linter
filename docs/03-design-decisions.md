# Design Decisions and Limitations

This doc explains what I chose, what I didn't, and what it costs for this project.

## Design decisions

### 1. Scope: logic errors and compile errors

- **Decision:** the linter reports logic errors, as the assignment asks, and also code that wouldn't compile.
- **Why:** in my testing, the logic-only prompt failed on snippets that don't compile. For example, func main() { return x + y } failed with json_validate_failed instead of returning a review. My guess is the model couldn't settle whether a compile error counted as a logic error. After I added compile errors to the scope, the same snippet returned a normal result. Compile errors are also useful to report in their own right.
- **Alternatives:** logic errors only. That's the version that failed on code that doesn't compile.
- **Trade-off:** the reported issues aren't only logic errors. Style problems are still out of scope.

### 2. Languages: Go and TypeScript

- **Decision:** Go and TypeScript are the two supported languages.
- **Why:** they're the languages this project is written in, so I can judge whether a review is right. They also go wrong in different ways: Go has panics, nil maps and shared slices, and TypeScript has coercion, `||` vs `??` and types that are erased at runtime. That's a good test of whether the prompt adapts to the language.

### 3. AI gateway: provider behind a small interface

- **Decision:** the service talks to the LLM through an `LLM` interface that takes text in and returns text out. Groq is the only implementation, using `openai/gpt-oss-120b`.
- **Why:**
  - Prompts, the schema and parsing live in the service, and the Groq client (`groq/client.go`) only sends a request and returns the reply. Another provider could replace it without touching the lint logic, and the service can be tested.
  - 120b had fewer strict JSON failures than 20b.
- **Alternatives:** an SDK, or putting the prompt logic inside the client.
- **Trade-off:** the service relies on strict structured output so only supported models will work.

### 4. Prompt engineering

- **Decision:** a system prompt built from three parts: universal guidance, task boundaries and guidance for the selected language. The code goes in the user message with line numbers.
- **Why:**
  - Each finding must name a concrete trigger and consequence, which cuts down false positives.
  - The language guidance lists real gotchas and things that look like bugs but aren't.
  - Line numbers let the model point at lines instead of counting them.
  - Keeping the code in the user message, separate from the instructions, makes prompt injection harder.
- **Trade-off:** a long prompt costs tokens on every request.

### 5. Structured output: strict JSON schema

- **Decision:** Groq's strict `json_schema` mode, with the schema defined in `service/schema.go`.
- **Why:** JSON mode only guarantees valid JSON, not the right shape. Strict mode makes every reply match `{ issues: [{ lines, explanation, fix }] }`, which maps directly to the three things the output must show.
- **Alternatives:** JSON mode, or describing the format in the prompt and parsing free text.
- **Trade-off:**
  - Strict mode sometimes fails with `json_validate_failed`, so the client retries once.
  - Strict mode allows empty strings. I tried `minLength: 1` in the schema, but Groq enforces it by failing the whole request rather than preventing the empty string, which would lose the valid issues too. So blank issues are dropped one by one in `parseIssues` instead.

### 6. API endpoint and error handling

- **Decision:**
  - A single `POST /lint` endpoint on the standard library's `net/http`, with no framework.
  - The service decides **what** went wrong, using the error types in `model`. The handler decides **how** to report it as an HTTP status.
- **Why:**
  - With two routes, a framework would add dependencies without saving code. Go's router supports `POST /lint` patterns directly.
  - The service has no HTTP knowledge, and the handler has no lint knowledge.
  - Users get short, friendly messages. Groq's error details are logged but never sent to the client.
- **Trade-off:** CORS and request logging are written by hand, and there's no panic recovery middleware.

### 7. Caching

- **Decision:** an in-memory cache with a TTL and a size limit (`internal/cache`). The key is `sha256(language + "\x00" + code)`, and only successful results are stored.
- **Why:** LLM calls are slow, cost tokens and count against Groq's rate limits. A cache hit skips Groq completely.
- **Alternatives:** Redis may survives restarts and works across instances.
- **Trade-off:** the cache is lost on restart and not shared between instances.

### 8. Frontend state

- **Decision:** a zustand store (`stores/lint-store.ts`) with a single `status` field (`"idle" | "loading" | "success" | "error"`), and the request in flight is cancelled whenever it becomes stale.
- **Why:**
  - Zustand needs no providers or reducers, which fits one small store. Components read single values through selectors, so typing doesn't re-render the output panel.
  - One `status` field instead of `isLoading` / `hasError` flags means the UI can only be in one state at a time.
  - Clicking **Lint** again, editing the code or switching the language aborts the old request and clears the old result. An old response can never overwrite a newer one, and issues never point at lines that have since changed.
- **Alternatives:** Redux Toolkit, which is more structure than one store needs, or React state passed between the panels.
- **Trade-off:** the result disappears as soon as the user edits the code.

## Limitations

- **Results aren't deterministic.** The same code can get a slightly different review, and the model can report false positives or miss real bugs.
- **Fixes aren't checked.** Suggested code is never compiled or run.
- **Two languages and 20,000 bytes.** Larger snippets are rejected.
- **The cache is local.** It's lost on restart and not shared between instances.
- **No protection on the API.** There's no rate limiting or authentication on `/lint` implemented.
- **API types are copied manually.** The TypeScript types in `types/lint.ts` mirror the Go structs, so they can drift apart.
- **No automated tests.** The prompt was tested by hand and the backend has no unit tests.

## Future improvements

- **Unit tests** for the service with a fake `LLM`, especially `validate` and `parseIssues`.
- **Automated prompt tests:** a fixed set of snippets with expected answers, run against the API.
- **Redis** for the cache, with the model and a prompt version in the key.
- **Rate limiting** on `/lint`.
- **Shared types**, generated from one source or validated with a schema library like Zod.
