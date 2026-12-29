# contextdb playground

Hosted kitchen-sink playground for ContextDB `v1.0.0`. It demonstrates source credibility, contradiction tracking, agent memory, auditor workflows, Pipe/CQL DSL queries with counterfactual filtering and token budgets, and system-level acquisition and ranking surfaces.

## Run locally

This repo expects a sibling checkout of `contextdb` because `go.mod` uses:

```go
replace github.com/antiartificial/contextdb => ../contextdb
```

Start the backend:

```bash
go run . --dev --addr :8080
```

Start the frontend:

```bash
cd frontend
pnpm install
pnpm dev
```

The default password is `contextdb`, or set `PLAYGROUND_PASSWORD`.

## Current surface

| Area | Status |
|:-----|:-------|
| Scenario explorer | Live |
| Newsroom source credibility and conflicts | Live |
| Agent memory decay and retrieval scoring | Live |
| Auditor narratives, belief diff, gaps, calibration, retraction, erasure, active learning | Live |
| Pipe/CQL DSL REPL with rerank syntax, client filters (`EXCLUDE SOURCES`, `where`), and `max_tokens` budgets | Live |
| Token-budgeted retrieval preview (`POST /api/platform/budgeted-retrieve`) | Live in the System tab |
| Acquisition dry-run preview | Live in the System tab |
| Acquisition receipts and retry recommendations | Live in the System tab |
| Explain-rank comparison | Live in the System tab |
| Full Svelte admin dashboard (metrics, ranking, debugger, operations, claim feedback) | Lives in the main contextdb server on observe port `7702` |
| Release-health artifacts, schema catalog, closure bundle, ranking baseline verification | Lives in the main contextdb repo and docs |

## Notes

The playground is demo-first. It embeds ContextDB `v1.0.0` in-process with seeded datasets. Production APIs, bearer auth/RBAC, OpenAPI/SDKs, release-health workflows, docs, and the full admin dashboard live in [`antiartificial/contextdb`](https://github.com/antiartificial/contextdb).
