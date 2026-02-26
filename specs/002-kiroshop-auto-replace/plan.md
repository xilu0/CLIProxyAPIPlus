# Implementation Plan: KiroShop Auto-Replace Enhancement

**Branch**: `002-kiroshop-auto-replace` | **Date**: 2026-02-26 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/002-kiroshop-auto-replace/spec.md`

## Summary

Enhance `cpa-client kiroshop-replace` to: (1) auto-iterate all deliveries when `--delivery` is omitted, (2) upload newly replaced accounts to a management server via the existing `UploadKiroCredential` function, and (3) support configurable ban re-check intervals with `--check-interval` (default 60s). Requires adding a `GetAccountDetails` API method to fetch credential data for new accounts after replacement.

## Technical Context

**Language/Version**: Go 1.26.0
**Primary Dependencies**: `github.com/spf13/cobra` (CLI framework), `net/http` (HTTP client), `encoding/json`
**Storage**: N/A (no local persistence beyond existing client config)
**Testing**: `go test ./...` (standard Go testing)
**Target Platform**: Linux/macOS CLI
**Project Type**: CLI tool (subcommand of `cpa-client`)
**Performance Goals**: N/A (interactive CLI, single-user)
**Constraints**: Must not break existing `--delivery` behavior; KiroShop API rate limits apply
**Scale/Scope**: Typically 1-10 deliveries per order, 1-50 accounts per delivery

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity & Clarity | PASS | Sequential delivery iteration, no new abstractions; reuses existing upload function |
| II. Explicit Error Handling | PASS | All errors logged with context; per-delivery fault isolation; no discarded errors |
| III. Interface-Driven Design | PASS | No new interfaces needed; extends existing `KiroShopClient` struct |
| IV. Testing Discipline | PASS | New logic testable with mocked HTTP responses; table-driven tests for delivery iteration |
| V. Package Organization | PASS | Changes confined to existing packages: `cmd/client/`, `internal/client/` |
| VI. Concurrency Safety | PASS | Sequential processing; no new goroutines; existing signal handling reused |
| VII. Security by Default | PASS | API key passed via flag (not logged); credentials handled in-memory only |
| VIII. Consistent API Contracts | PASS | CLI contract documented; backward-compatible flag changes |

**Post-Phase 1 Re-check**: All principles still satisfied. No new packages, interfaces, or concurrency patterns introduced.

## Project Structure

### Documentation (this feature)

```text
specs/002-kiroshop-auto-replace/
├── plan.md              # This file
├── research.md          # Phase 0: technical decisions
├── data-model.md        # Phase 1: entity definitions
├── quickstart.md        # Phase 1: usage guide
├── contracts/           # Phase 1: CLI interface contract
│   └── cli-interface.md
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
cpa-client/
├── cmd/client/
│   └── main.go              # Flag registration, RunE refactor
└── internal/client/
    ├── kiroshop.go           # New methods: GetAccountDetails, processAllDeliveries, processDelivery
    ├── kiroshop_test.go      # Tests for new logic
    └── kiro_upload.go        # Unchanged (UploadKiroCredential reused as-is)
```

**Structure Decision**: All changes are within the existing `cpa-client` module. No new packages or directories needed. The feature adds methods to the existing `KiroShopClient` and refactors the command's RunE function.

## Complexity Tracking

> No constitution violations. Table intentionally empty.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
