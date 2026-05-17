# Makefile for the v1 ETH foundation worktree.
#
# These targets wrap the canonical commands used by .github/workflows/v1-tests.yml
# so developers can run the exact same checks locally without copy-pasting CI yaml.
#
# Note: Make requires tab indentation in recipes. Do not convert tabs to spaces.

GO        ?= go
GOWORK    ?= off
GOFLAGS_TEST ?= -count=1 -v
INT_TIMEOUT  ?= 5m

PKG_ETH       := ./p2p/eth/...
PKG_HARNESS   := ./p2p/eth/testharness/...

.PHONY: help unit vet integration anvil-up foundry-test clean check

help: ## Show this help.
	@echo "Targets:"
	@echo "  help          Show this help (default)."
	@echo "  vet           Run go vet over p2p/eth and the test harness."
	@echo "  unit          Run unit tests (no build tags) for p2p/eth + harness."
	@echo "  integration   Run integration tests with -tags integration (requires anvil)."
	@echo "  anvil-up      Start anvil on :8545 in the foreground (manual debug)."
	@echo "  foundry-test  Run 'forge test -vvv' in core/contracts if present."
	@echo "  check         vet + unit + integration (non-blocking)."
	@echo "  clean         Remove stray *.log files in the worktree."

unit: ## Unit tests.
	GOWORK=$(GOWORK) $(GO) test $(PKG_ETH) $(PKG_HARNESS) $(GOFLAGS_TEST)

vet: ## go vet.
	GOWORK=$(GOWORK) $(GO) vet $(PKG_ETH) $(PKG_HARNESS)

integration: ## Anvil integration tests.
	GOWORK=$(GOWORK) $(GO) test -tags integration $(PKG_ETH) $(GOFLAGS_TEST) -timeout $(INT_TIMEOUT)

anvil-up: ## Run anvil in the foreground on :8545 (manual debugging only).
	anvil --port 8545 --chain-id 31337

foundry-test: ## Forge test if Part A's contracts are present.
	@if [ -f core/contracts/foundry.toml ]; then \
		cd core/contracts && forge test -vvv; \
	else \
		echo "Part A contracts not present"; \
	fi

clean: ## Remove stray *.log files.
	@find . -maxdepth 4 -type f -name '*.log' -print -delete 2>/dev/null || true

check: vet unit ## Run vet + unit, then integration (non-blocking).
	@GOWORK=$(GOWORK) $(GO) test -tags integration $(PKG_ETH) $(GOFLAGS_TEST) -timeout $(INT_TIMEOUT) || true
