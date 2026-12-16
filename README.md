# Multi Language Linter

An AI code linter. Paste Go or TypeScript into the web UI and get back a list of issues. Each issue gives the affected lines, an explanation and a suggested fix.

The frontend is React + Vite. The backend is a Go HTTP server that sends the code to an LLM on [Groq](https://groq.com) with a strict JSON schema and caches the results in memory.

## Documentation in this repo

You can check full documentation in /docs. [Read this first](/docs/README.md)

## Project structure

```
.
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

- Go 1.27+
- Node.js 22+ and [pnpm](https://pnpm.io)
- A Groq API key ([console.groq.com/keys](https://console.groq.com/keys))

## Setup

Clone this repo:

```bash
git clone https://github.com/teruyukii/code-linter.git
cd code-linter
```

### Backend

```bash
cd backend
cp .env.example .env    # then set GROQ_API_KEY
go run ./cmd/api
```

The server listens on `http://localhost:8080`.

### Frontend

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
      "lines": "4",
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

Errors return `{ "error": "<message>" }` with one of these statuses:

| Status | Meaning                                                               |
| ------ | --------------------------------------------------------------------- |
| 400    | Invalid JSON, missing or unsupported language, empty or too-long code |
| 413    | Request body over 64 KiB                                              |
| 502    | The LLM call failed or returned an invalid response                   |
| 503    | Groq rate limit hit, try again later                                  |
| 504    | Request timed out                                                     |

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
