# personal-website

Source for [farhamahmad.com](https://farhamahmad.com): a personal site with AI-assisted search over career content.

```
apps/
  web/   React + Vite + Tailwind frontend (Cloudflare)
  api/   Go API: content, hybrid lexical + semantic search, Gemini summaries (SSE)
```

## Development

Local development needs no secrets. Without `GEMINI_API_KEY` the API uses a deterministic fake LLM.

```bash
make setup   # git hooks (gitleaks) + frontend deps
make dev     # API on :8103 (fake LLM) + Vite dev server
make test    # go vet, go test -race, eslint
make docker  # build the arm64 API image
```

## API configuration

| Variable | Default | Notes |
|---|---|---|
| `PORT` | `8103` | |
| `BIND_ADDRESS` | `0.0.0.0` | |
| `RTE` | `dev` | `prod` enables strict CORS and requires `GEMINI_API_KEY` |
| `GEMINI_API_KEY` | unset | Prod only, injected at deploy time from 1Password |

Endpoints: `GET /healthz`, `GET /api/v1/content`, `GET /api/v1/search?query=…` (Server-Sent Events: `documents`, `summary`, `error`, `complete`).
