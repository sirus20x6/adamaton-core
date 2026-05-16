# Agent instructions — adamaton-core

> **🚫 BLOCKING — never commit to `main` directly.** Adamaton's pre-commit hook hard-rejects commits to `main`/`master` from the canonical checkout. Always start with:
> ```bash
> cd /thearray/git/Adamaton && bin/adam claim 'core'/<task>
> ```
> This creates a worktree on a feature branch where you can work freely. If you accidentally edited main, run `bin/adam rescue` from the umbrella to recover. See [umbrella CLAUDE.md](../CLAUDE.md) for the full agent workflow.

Shared library code consumed by every other sub-repo. Changes here ripple — be conservative with public APIs.

## Before you edit

From the umbrella:

```bash
bin/adam claim core/<task>
```

This writes `.locks/core-<task>.json` so other agents see what you're touching. `core/llmclient/` and `core/octen/` are explicitly flagged as shared paths — run `bin/adam status --conflicts` before claiming.

## Build / test

```bash
go build ./...
go test ./...
```

`pgutil/pgutil_test.go` boots a real Postgres via testcontainers; Docker must be running.

## Gotchas

- **No `replace` directives** in this repo's `go.mod`. Local dev resolves through the umbrella's `go.work`. CI inside this repo alone uses the tagged version pinned in each downstream sub-repo.
- **`octen` emits 1024-dim vectors**. Any caller using `pgvector(N)` must match. Carried over from the evo memory `octen_embedding_dim`.
- **`credentialstore` AES key is loaded from env** — `CREDSTORE_MASTER_KEY` (32 raw bytes base64-encoded). See `credentialstore/THREAT_MODEL.md` before touching the store schema.
- **`workerregistry.Register` is fire-and-forget**. Workers should call it once on boot; the heartbeat goroutine runs forever. Don't add blocking behavior to its callers.
- **Bumping `core` requires bumping every downstream pin**. After merge, run `bin/adam bump core` from the umbrella, then `bin/adam bump <each-downstream>` as their PRs land.

## Universal rules

See `../CLAUDE.md` in the umbrella for the cross-repo contract (commit style, no force-push, no `--no-verify`, etc.).
