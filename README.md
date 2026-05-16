# adamomaton-core

Shared Go foundation for every Adamomaton component. Bottom of the dep stack — owns no schemas, listens on no ports, talks to no network on its own.

Every other sub-repo's `go.mod` pins `github.com/sirus20x6/adamomaton-core`.

## Layout

| Dir | Purpose |
|---|---|
| `pgutil/` | `pgxpool` connect/migrate helpers, healthcheck loop, in-process testcontainer-postgres harness |
| `llmclient/` | Anthropic + OpenAI HTTP client with cache control, retries, JSONL trace sink |
| `octen/` | Client for the Octen embedding sidecar (1024-dim vectors) |
| `executor/cli/` | Subprocess executor shim used by evolve + delegator (sandboxed CLI invocation) |
| `workerregistry/` | Self-registration + telemetry pings for Temporal workers (heartbeat → `nodes` page) |
| `subprocess/` | Cross-platform process spawner (unix + windows code paths) |
| `types/` | Shared protocol types referenced by multiple sub-repos |
| `config/` | Viper-backed config loader, env + file resolution |
| `envutil/` | `getenv-or-default`, secret redaction helpers |
| `metrics/` | Prometheus registry wrapper |
| `credentialstore/` | AES-encrypted credential store (see `credentialstore/THREAT_MODEL.md`) |

## Build

```bash
go build ./...
```

## Test

```bash
go test ./...
```

The `pgutil` tests spin up a real Postgres via testcontainers — Docker must be reachable.

## Dev DSN / endpoints

None. This module is library-only.

## Where this fits

Imported by every other sub-repo in the umbrella (`adamomaton-knowledge`, `adamomaton-deepresearch`, `adamomaton-platform`, `adamomaton-delegator`, `adamomaton-evolve`). Has zero dependencies on them. See `docs/ARCHITECTURE.md` in the umbrella for the full DAG.
