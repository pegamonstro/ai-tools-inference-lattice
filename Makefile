# Portable checks for ai-tools-inference-lattice.
#
# `make check` is the command both agents and CI run. It is offline, needs only
# git + python3, and covers docs hygiene and secret-shaped strings. It does not
# build, deploy, reach the LAN, or touch hardware.
#
# `make test` (Go build + tests) is not wired into CI yet; see agents/PLAN.md T7.

PYTHON ?= python3
GO ?= go

.PHONY: check docs-lint secret-scan test

check: docs-lint secret-scan

docs-lint:
	@$(PYTHON) scripts/docs_lint.py

secret-scan:
	@$(PYTHON) scripts/secret_scan.py

test:
	@$(GO) build ./...
	@$(GO) test ./...
