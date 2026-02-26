# Implementation Plan: KiroShop Account Auto-Replace

**Branch**: `001-kiroshop-account-replace` | **Date**: 2026-02-26 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-kiroshop-account-replace/spec.md`

## Summary

Add a `kiroshop-replace` subcommand to the `cpa-client` CLI that automates
banned account replacement. The command authenticates with the KiroShop API
(`https://kiroshop.xyz`), continuously polls product inventory, and triggers
the batch-replace-banned endpoint when stock becomes available for a specified
order delivery. Supports optional pre-flight ban checking, 3-tier credential
input (flags → env vars → interactive prompt), and graceful long-running
operation with JWT token refresh.

## Technical Context

**Language/Version**: Go 1.26.0
**Primary Dependencies**: `github.com/spf13/cobra` (CLI framework),
  `net/http` (HTTP client), `golang.org/x/term` (password masking),
  `encoding/json` (API serialization), `github.com/golang-jwt/jwt/v5`
  (JWT expiry parsing — already in go.sum)
**Storage**: N/A (no local persistence beyond existing client config)
**Testing**: `go test` with table-driven tests, `httptest` for mock server
**Target Platform**: Linux, macOS (CLI tool)
**Project Type**: CLI subcommand extension
**Performance Goals**: N/A (single-user CLI, polling interval ≥10s)
**Constraints**: Must not block main goroutine; graceful Ctrl+C handling
**Scale/Scope**: Single user, single order/delivery per invocation

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity & Clarity | PASS | Single-purpose command; no abstractions beyond what exists in `internal/client/` |
| II. Explicit Error Handling | PASS | All HTTP calls and JSON parsing must wrap errors with context |
| III. Interface-Driven Design | PASS | KiroShop client is a concrete struct (no interface needed — single implementation, Rule of Three) |
| IV. Testing Discipline | PASS | Table-driven tests for API response parsing; `httptest.Server` for HTTP mocking |
| V. Package Organization | PASS | New file `internal/client/kiroshop.go` follows existing pattern (`kiro_usage.go`, `kiro_upload.go`) |
| VI. Concurrency Safety | PASS | Polling loop uses `context.Context` for cancellation; no shared mutable state |
| VII. Security by Default | PASS | JWT tokens not logged; password input masked; HTTPS enforced (kiroshop.xyz) |
| VIII. Consistent API Contracts | N/A | This is a client, not a server endpoint |

No violations. No Complexity Tracking entries needed.

## Project Structure

### Documentation (this feature)

```text
specs/001-kiroshop-account-replace/
├── plan.md              # This file
├── spec.md              # Feature specification
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (KiroShop API contracts)
├── checklists/          # Quality checklists
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
cmd/client/
└── main.go              # Add kiroshop-replace command registration + RunE handler

internal/client/
├── kiroshop.go          # KiroShopClient: login, products, order, replace, check-ban
└── kiroshop_test.go     # Table-driven tests with httptest mock server
```

**Structure Decision**: Follows the established `internal/client/` pattern where
each feature area gets its own file (`kiro_usage.go`, `kiro_upload.go`,
`auth_health.go`). The new `kiroshop.go` contains the KiroShop API client and
all data types. The command handler in `main.go` wires CLI flags to the client,
matching the existing cobra command pattern.

## Complexity Tracking

> No violations detected. Table left empty.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
