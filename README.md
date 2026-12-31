# contextdb playground (`v2.0.0`)

Hosted kitchen-sink playground for ContextDB `v1.7.0`. It demonstrates source credibility, contradiction tracking, agent memory, auditor workflows, Pipe/CQL DSL queries with counterfactual filtering and token budgets, multi-agent quorum branches, weighted cross-namespace virtual views, declarative governance policies with PII redaction, and tamper-evident audit verification.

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

## Current surface (`v2.0.0`)

| Area | Status |
|:-----|:-------|
| Scenario explorer | Live |
| Newsroom source credibility and conflicts | Live |
| Agent memory decay and retrieval scoring | Live |
| Auditor narratives, belief diff, gaps, calibration, retraction, erasure, active learning | Live |
| Pipe/CQL DSL REPL with rerank syntax, client filters (`EXCLUDE SOURCES`, `where`), and `max_tokens` budgets | Live |
| Multi-agent staged branches & quorum endorsements (`POST /api/platform/branch-quorum-demo`) | Live in the System tab |
| Cross-namespace weighted virtual read views (`POST /api/platform/virtual-view`) | Live in the System tab |
| Declarative governance policies & PII redaction (`POST /api/platform/governance-policy`) | Live in the System tab |
| SHA-256 hash-chained audit verification (`GET /api/platform/audit-verify`) | Live in the System tab |
| Token-budgeted retrieval preview (`POST /api/platform/budgeted-retrieve`) | Live in the System tab |
| Acquisition dry-run preview, receipts, retry recommendations, and explain-rank | Live in the System tab |
| Native MCP server, SSE/gRPC belief streams, and Admin UI v2 (Graph Explorer, DSL Workbench, Quarantine Triage) | Lives in [`antiartificial/contextdb`](https://github.com/antiartificial/contextdb) |
| Enterprise OIDC/JWKS, rotatable API keys, Local/Vault/AWS/GCP KMS DEK rotation, BM25 + HTTP reranker, Postgres read replicas | Lives in [`antiartificial/contextdb`](https://github.com/antiartificial/contextdb) |

## Notes

The playground is demo-first. It embeds ContextDB `v1.7.0` in-process with seeded datasets. Production APIs, bearer auth/RBAC, OpenAPI/SDKs, MCP server, SSE streams, and the full admin dashboard live in [`antiartificial/contextdb`](https://github.com/antiartificial/contextdb).
