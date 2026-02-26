<!--
  Sync Impact Report
  ==================
  Version change: 0.0.0 → 1.0.0 (initial ratification)
  Modified principles: N/A (initial version)
  Added sections:
    - 8 Core Principles (I–VIII)
    - Code Quality Standards
    - Development Workflow
    - Governance
  Removed sections: N/A
  Templates requiring updates:
    - .specify/templates/plan-template.md ✅ compatible (Constitution Check section present)
    - .specify/templates/spec-template.md ✅ compatible (no principle-specific references)
    - .specify/templates/tasks-template.md ✅ compatible (phase structure aligns with principles)
  Follow-up TODOs: None
-->

# CLIProxyAPIPlus Constitution

## Core Principles

### I. Simplicity & Clarity

All code MUST be straightforward and readable. Go's philosophy of
"clear is better than clever" governs every design decision.

- Prefer explicit code over abstractions that hide behavior
- Functions MUST do one thing; package-level APIs MUST be minimal
- Avoid premature generalization — extract common patterns only when
  three or more concrete uses exist (Rule of Three)
- YAGNI: do not build for hypothetical future requirements
- Every new dependency MUST be justified; prefer the standard library
  when it provides adequate functionality

**Rationale**: Go's strength lies in its simplicity. Over-engineering
increases cognitive load and maintenance burden disproportionately in
a proxy system where clarity of data flow is critical.

### II. Explicit Error Handling (NON-NEGOTIABLE)

All errors MUST be handled explicitly at the point of occurrence.

- NEVER use `_` to discard errors unless the function's documentation
  explicitly states the error can be safely ignored
- Errors MUST be wrapped with context using `fmt.Errorf("...: %w", err)`
  to preserve the error chain
- Sentinel errors MUST be defined as package-level variables
  (`var ErrNotFound = errors.New(...)`) for errors that callers check
- Panics MUST NOT be used for expected error conditions; they are
  reserved for truly unrecoverable programmer errors
- HTTP handlers MUST return structured error responses with appropriate
  status codes; internal details MUST NOT leak to clients

**Rationale**: In a multi-provider proxy, errors propagate across
network boundaries. Explicit, well-wrapped errors are essential for
debugging production issues across providers.

### III. Interface-Driven Design

Components MUST communicate through small, focused interfaces.

- Interfaces MUST be defined by the consumer, not the implementer
  (Go convention: accept interfaces, return structs)
- Interfaces SHOULD contain 1–3 methods; larger interfaces indicate
  a design smell and MUST be decomposed
- Provider implementations (auth, translator, access) MUST satisfy
  shared interfaces to enable uniform request routing
- Mock implementations MUST exist for all interfaces used in tests

**Rationale**: CLIProxyAPIPlus supports multiple AI providers. Clean
interfaces ensure new providers can be added without modifying
existing routing, translation, or auth infrastructure.

### IV. Testing Discipline

All non-trivial logic MUST have corresponding test coverage.

- Unit tests MUST live alongside source files (`*_test.go` in the
  same package)
- Table-driven tests MUST be used when testing multiple input/output
  combinations
- Test helpers MUST call `t.Helper()` to produce accurate failure
  locations
- External service calls MUST be mocked in unit tests; integration
  tests that hit real endpoints MUST be guarded with build tags
  (`//go:build integration`)
- Race conditions MUST be caught: CI MUST run tests with `-race` flag
- Test names MUST follow `TestFunctionName_Scenario_ExpectedBehavior`
  pattern for clarity

**Rationale**: A proxy system has many edge cases across providers,
streaming protocols, and token states. Comprehensive tests prevent
regressions when adding providers or modifying translation logic.

### V. Package Organization & Boundaries

Package structure MUST follow Go conventions and enforce clear
dependency boundaries.

- `internal/` packages MUST NOT be imported by external consumers;
  use `sdk/` for public APIs
- Circular dependencies are FORBIDDEN; if detected, refactor by
  extracting shared types into a dedicated package
- Each package MUST have a single, well-defined responsibility:
  - `internal/auth/<provider>/`: OAuth flow + token management
  - `internal/translator/<provider>/`: Protocol translation
  - `internal/access/`: Credential routing and selection
  - `internal/store/`: Token persistence backends
- Package names MUST be short, lowercase, singular nouns (no
  `utils`, `common`, `helpers`, or `misc` packages)
- Shared types used across packages MUST reside in a dedicated
  types or domain package, not duplicated

**Rationale**: Clear package boundaries prevent the codebase from
becoming a tangled graph of cross-dependencies as new providers
and features are added.

### VI. Concurrency Safety

All concurrent operations MUST be safe and well-structured.

- Goroutines MUST have clear ownership and lifecycle management;
  every goroutine MUST have a cancellation path via `context.Context`
- Shared mutable state MUST be protected with `sync.Mutex` or
  managed through channels — document which approach is used and why
- Prefer `sync.RWMutex` for read-heavy shared state (e.g., token
  caches, configuration)
- Background goroutines (token refresh, file watchers) MUST implement
  graceful shutdown via `context.Context` cancellation
- Channel usage MUST follow the principle: the sender closes the
  channel, never the receiver

**Rationale**: The proxy manages concurrent requests across multiple
providers, background token refresh, and file watchers. Race
conditions in token management could cause auth failures or data
corruption.

### VII. Security by Default

Security MUST be considered in every code path that handles
credentials, tokens, or user data.

- OAuth tokens and API keys MUST NEVER be logged, even at debug level
- Secrets MUST NOT appear in error messages returned to clients
- All HTTP clients MUST enforce TLS; plain HTTP MUST be rejected for
  production provider endpoints
- Token files MUST be stored with restrictive permissions (0600)
- Input validation MUST occur at system boundaries: API request
  handlers, config loading, and CLI flag parsing
- Dependencies MUST be kept up to date; `go mod tidy` MUST pass
  cleanly; known CVEs in dependencies MUST be addressed promptly

**Rationale**: As a proxy handling OAuth tokens for multiple AI
providers, a security breach could compromise all connected provider
accounts. Defense in depth is mandatory.

### VIII. Consistent API Contracts

All API endpoints MUST follow consistent conventions for request
and response formats.

- OpenAI-compatible endpoints MUST faithfully implement the OpenAI
  API specification for the features they support
- Streaming responses MUST use proper SSE format with correct
  `Content-Type` headers and flush behavior
- Provider-specific quirks MUST be handled in the translator layer,
  not in shared API handlers
- Breaking changes to public API or SDK MUST be versioned and
  documented in CHANGELOG
- Configuration format changes MUST maintain backward compatibility
  or provide clear migration paths

**Rationale**: Clients depend on stable, spec-compliant API behavior.
Translation inconsistencies between providers erode user trust and
create hard-to-debug integration issues.

## Code Quality Standards

- **Formatting**: All code MUST pass `gofmt` / `goimports` with no
  modifications. CI MUST enforce this as a gate.
- **Linting**: `golangci-lint` MUST pass with the project's
  configured ruleset. New lint suppressions (`//nolint`) MUST include
  a justification comment.
- **Documentation**: Exported functions, types, and packages MUST
  have GoDoc comments. Comments MUST describe behavior, not restate
  the function signature.
- **Build**: `go vet ./...` MUST pass with zero findings.
- **Module hygiene**: `go.mod` and `go.sum` MUST be committed and
  kept in sync. `go mod tidy` MUST produce no diff.

## Development Workflow

- **Branch strategy**: Feature branches MUST be created from `main`.
  Branch names MUST follow `<type>/<description>` format
  (e.g., `feature/kiro-auth`, `fix/token-refresh`).
- **Commit messages**: MUST follow Conventional Commits format
  (`feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore:`).
- **Code review**: All changes MUST be submitted via pull request.
  PRs MUST pass CI checks before merge.
- **Plus-specific rule**: This Plus repository ONLY accepts PRs
  related to third-party provider support (GitHub Copilot, Kiro,
  or new third-party providers). All other changes MUST go to the
  mainline CLIProxyAPI repository.
- **Hot-reload safety**: Changes to configuration or auth file
  handling MUST be tested with the hot-reload watcher to verify
  no race conditions during reload.

## Governance

This constitution is the authoritative reference for development
standards in CLIProxyAPIPlus. All pull requests and code reviews
MUST verify compliance with these principles.

**Amendment procedure**:
1. Propose changes via pull request modifying this file
2. Changes MUST include rationale and impact assessment
3. Version MUST be incremented per semantic versioning:
   - MAJOR: Principle removal or incompatible redefinition
   - MINOR: New principle or material expansion of guidance
   - PATCH: Clarification, wording, or non-semantic refinement
4. Dependent templates MUST be reviewed for consistency after
   any MINOR or MAJOR amendment

**Compliance review**: At least one reviewer per PR MUST
explicitly confirm constitution compliance. Violations MUST be
resolved before merge unless a documented exception is granted
in the Complexity Tracking table of the implementation plan.

**Runtime guidance**: Refer to `CLAUDE.md` for development
commands, architecture details, and provider-specific notes.

**Version**: 1.0.0 | **Ratified**: 2026-02-26 | **Last Amended**: 2026-02-26
