# GitHub Actions workflows for the v1 ETH foundation

This directory holds the CI workflows that gate the v1.0 on-chain test
suite. There is one workflow today:

## `v1-tests.yml`

Runs on every `push` and `pull_request`, and can be triggered manually via
the GitHub UI / `gh workflow run` (`workflow_dispatch`). Concurrent runs on
the same ref cancel each other so the queue stays short.

Three jobs:

### `unit`

- `actions/setup-go@v5` with Go 1.25 (matches `go.mod`).
- `GOWORK=off go vet ./p2p/eth/... ./p2p/eth/testharness/...`
- `GOWORK=off go test ./p2p/eth/... ./p2p/eth/testharness/... -count=1 -timeout 60s -v`

This is the green-today job: D1's harness tests all use `t.Skip` when
Foundry tooling is missing, so the unit job passes regardless of which
sibling parts have landed. Treat a red `unit` job as a real regression.

### `anvil-integration`

- `needs: unit`.
- Installs Foundry via `foundry-rs/foundry-toolchain@v1`, then prints
  `forge --version && anvil --version && cast --version` for traceability.
- Runs `GOWORK=off go test -tags integration ./p2p/eth/... -count=1 -timeout 5m -v`.
- The integration step has `continue-on-error: true` while Parts A/B/C are
  still landing — the run will go through and surface the output, but the
  workflow itself stays green so unrelated PRs aren't blocked.
- A follow-up step summarises the outcome and links to the Part docs.

Once Parts A, B, and C are merged, drop `continue-on-error: true` from
this job so failures become PR-blocking.

### `foundry`

- Installs Foundry, then checks for `core/contracts/foundry.toml`. If the
  file is absent (Part A hasn't landed yet), the step prints a skip
  notice and exits 0. Once Part A is in place, the job runs
  `forge test -vvv`.

## Reading failures while Parts A / B / C are landing

| Symptom                                                         | Likely cause                                                     |
| --------------------------------------------------------------- | ---------------------------------------------------------------- |
| `unit` red                                                       | Real regression in this branch — investigate.                     |
| `anvil-integration` red, "Integration status" step prints docs hints | Part B adapter still the stub from `p2p/eth/stubs.go`, or Part A contracts not deployed. Expected until those merges land. |
| `foundry` prints "Part A's contracts not present yet — skipping forge test." | Part A hasn't merged. No action needed.                          |
| `forge test` failing after Part A lands                          | A real contract regression — page Part A's owner.                |

## Running the same checks locally

The repo root ships a `Makefile` whose targets mirror the workflow:

```bash
make help          # list targets
make vet           # go vet only
make unit          # green-today unit tests
make integration   # the -tags integration suite (needs Foundry installed)
make foundry-test  # forge test, if core/contracts exists
make anvil-up      # run anvil on :8545 in the foreground (manual debug)
make check         # vet + unit + non-blocking integration
make clean         # remove stray *.log files
```

`make` and the workflow always invoke `go` with `GOWORK=off` so the
canonical sub-repo `go.mod` resolves, not the umbrella's `go.work`.

## Why no Sepolia job here?

Per Part D's spec, v1.0 ships without a nightly Sepolia workflow. A
follow-up PR can add one once a long-lived deployer key is stored as a
GitHub secret. The bash wrappers under `core/deploy/v1/sepolia/` are the
manual entry points until then.
