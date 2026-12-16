# Multi Language Linter

An AI code linter. Paste Go or TypeScript into the web UI and get back a list of issues. Each issue gives the affected lines, an explanation and a suggested fix.

The frontend is React + Vite. The backend is a Go HTTP server that sends the code to an LLM on [Groq](https://groq.com) with a strict JSON schema and caches the results in memory.

## Documentation in this repo

The full documentation is in [`docs/`](docs/README.md). Start with the index there.

| Doc                                                              | What it covers                                                                 |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| [Architecture](docs/01-architecture.md)                          | System overview, tech stack, request lifecycle, backend and frontend structure |
| [LLM integration](docs/02-llm-integration.md)                    | Model choice, prompt design, structured output, parsing, caching               |
| [Design decisions and improvements](docs/03-design-decisions.md) | Design choices, trade-offs, known limitations and future improvements          |

## Project structure

```
.
├── docker-compose.yml    runs backend + frontend
├── backend/              Go API server
│   ├── cmd/api/          entrypoint (main.go)
│   └── internal/
│       ├── cache/        in-memory TTL cache
│       ├── config/       env var loading
│       ├── groq/         Groq API client
│       ├── handler/      HTTP handlers, CORS and logging middleware
│       ├── model/        request/response types
│       └── service/      validation, prompts, schema, response parsing
└── frontend/             React + TypeScript + Vite UI
    └── src/
        ├── components/   editor, input/output panels, shadcn/ui components
        ├── lib/          API client, config
        └── stores/       zustand store
```

## Requirements

- A Groq API key ([console.groq.com/keys](https://console.groq.com/keys))

## Setup

Clone this repo:

```bash
git clone https://github.com/teruyukii/code-linter.git
cd code-linter
```

### With Docker

```bash
cp backend/.env.example backend/.env    # then set GROQ_API_KEY
docker compose up --build
```

Open `http://localhost:5173`. The API is on `http://localhost:8080`.

### Without Docker

#### Backend

```bash
cd backend
cp .env.example .env    # then set GROQ_API_KEY
go run ./cmd/api
```

The server listens on `http://localhost:8080`.

#### Frontend

In a second terminal:

```bash
cd frontend
cp .env.example .env
pnpm install
pnpm dev
```

Open `http://localhost:5173`.

## Configuration

### Backend (`backend/.env`)

| Variable          | Default                 | Description                               |
| ----------------- | ----------------------- | ----------------------------------------- |
| `GROQ_API_KEY`    | (required)              | Groq API key                              |
| `GROQ_MODEL`      | `openai/gpt-oss-120b`   | Groq model used for linting               |
| `PORT`            | `8080`                  | Port the server listens on                |
| `CACHE_TTL`       | `10m`                   | How long a lint result is cached          |
| `CACHE_MAX_ITEMS` | `500`                   | Max number of cached results              |
| `REQUEST_TIMEOUT` | `15s`                   | Timeout for a single lint request         |
| `ALLOWED_ORIGIN`  | `http://localhost:5173` | Origin allowed by CORS (the frontend URL) |

### Frontend (`frontend/.env`)

| Variable       | Default                 | Description      |
| -------------- | ----------------------- | ---------------- |
| `VITE_API_URL` | `http://localhost:8080` | Backend base URL |

## API

### `GET /healthz`

```json
{ "status": "ok" }
```

### `POST /lint`

Supported languages: `go`, `typescript`. Code is limited to 20,000 bytes.

Request:

```json
{
  "language": "go",
  "code": "package main\n\nfunc main() {\n\tx := 1\n}\n"
}
```

Response:

```json
{
  "language": "go",
  "issues": [
    {
      "lines": "Line 4",
      "explanation": "x is declared and not used.",
      "fix": "Remove x or use it."
    }
  ],
  "metadata": {
    "cached": false,
    "model": "openai/gpt-oss-120b"
  }
}
```

`metadata.cached` is `true` when the same language and code were linted within `CACHE_TTL`.

Errors return `{ "error": "<message>" }`. The message is written for the user and can be shown as-is. Statuses:

| Status | Meaning                                                                       |
| ------ | ----------------------------------------------------------------------------- |
| 400    | Invalid JSON, missing or unsupported language, empty code, or code over 20 KB |
| 413    | Request body over 64 KiB                                                      |
| 502    | Groq returned an error, or its reply couldn't be parsed                       |
| 503    | Groq is rate limiting or overloaded (Groq 429, 498 or 503), try again later   |
| 504    | The review took longer than `REQUEST_TIMEOUT`                                 |

Example error:

```json
{ "error": "Your code exceeds the 20 KB limit. Try linting a smaller snippet." }
```

Example:

```bash
curl -X POST http://localhost:8080/lint \
  -H "Content-Type: application/json" \
  -d '{"language":"typescript","code":"const x: number = \"a\";"}'
```

## Commands

| Where       | Command                         | What it does                 |
| ----------- | ------------------------------- | ---------------------------- |
| `backend/`  | `go run ./cmd/api`              | Run the API server           |
| `backend/`  | `go build -o bin/api ./cmd/api` | Build a binary               |
| `frontend/` | `pnpm dev`                      | Start the dev server         |
| `frontend/` | `pnpm build`                    | Type-check and build         |
| `frontend/` | `pnpm lint`                     | Run ESLint                   |
| `frontend/` | `pnpm preview`                  | Preview the production build |
