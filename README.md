# contextdb playground (`v3.0.0`)

Hosted kitchen-sink playground for ContextDB `v3.0.1`. It demonstrates source credibility, contradiction tracking, agent memory, auditor workflows, Pipe/CQL DSL queries with counterfactual filtering and token budgets, episodic-to-semantic sleep consolidation, canonical entity alias resolution with alias-expanded GDPR erasure, structured document chunking with citation spans, multi-agent quorum branches, weighted cross-namespace virtual views, declarative governance policies with PII redaction, and tamper-evident audit verification.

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

## Current surface (`v3.0.0`)

| Area | Status |
|:-----|:-------|
| Scenario explorer | Live |
| Newsroom source credibility and conflicts | Live |
| Agent memory decay and retrieval scoring | Live |
| Auditor narratives, belief diff, gaps, calibration, retraction, erasure, active learning | Live |
| Pipe/CQL DSL REPL with rerank syntax, client filters (`EXCLUDE SOURCES`, `where`), and `max_tokens` budgets | Live |
| Episodic-to-semantic sleep consolidation (`POST /api/platform/sleep-consolidate`) | Live in the System tab |
| Canonical entity alias registry & alias-expanded GDPR erasure (`POST /api/platform/entity-aliases`) | Live in the System tab |
| Structured document chunking with byte-offset & section citations (`POST /api/platform/ingest-document`) | Live in the System tab |
| Multi-agent staged branches & quorum endorsements (`POST /api/platform/branch-quorum-demo`) | Live in the System tab |
| Cross-namespace weighted virtual read views (`POST /api/platform/virtual-view`) | Live in the System tab |
| Declarative governance policies & PII redaction (`POST /api/platform/governance-policy`) | Live in the System tab |
| SHA-256 hash-chained audit verification (`GET /api/platform/audit-verify`) | Live in the System tab |
| Token-budgeted retrieval preview (`POST /api/platform/budgeted-retrieve`) | Live in the System tab |
| Acquisition dry-run preview, receipts, retry recommendations, and explain-rank | Live in the System tab |
| Native MCP `2025-03-26` server, `contextdb shell` REPL, SSE/gRPC belief streams, and Svelte 5 Admin UI v3 | Lives in [`antiartificial/contextdb`](https://github.com/antiartificial/contextdb) |
| Multi-node Scaled Mode (`LISTEN/NOTIFY`, lag-aware read replicas, HTTP vector offload), per-tenant quotas, OIDC/JWKS, and Cloud KMS | Lives in [`antiartificial/contextdb`](https://github.com/antiartificial/contextdb) |

## Notes

The playground is demo-first. It embeds ContextDB `v3.0.1` in-process with seeded datasets. Production APIs, bearer auth/RBAC, OpenAPI/SDKs, MCP `2025-03-26`, `contextdb shell`, SSE streams, Scaled Mode, and the embedded Svelte 5 Admin UI live in [`antiartificial/contextdb`](https://github.com/antiartificial/contextdb).
