# Research: KiroShop Account Auto-Replace

## R1: JWT Token Expiry Detection

**Decision**: Parse JWT claims to extract `exp` field for proactive re-auth.

**Rationale**: The KiroShop API returns a standard JWT with `exp` claim
(observed: ~72h validity from the sample tokens in `secripts/kiroshop.sh`).
Parsing the claims (base64 middle segment) without verifying the signature
is sufficient — we only need the expiry timestamp, not validation.

**Alternatives considered**:
- Wait for 401 response then re-auth: Simpler but causes a failed request
  and potential race condition during replacement.
- Fixed timer (e.g., re-auth every 1h): Works but wasteful; JWT may last
  days. Chose expiry-based approach.

**Implementation**: Decode JWT middle segment (base64), extract `exp` as
Unix timestamp, re-auth when `time.Now().Unix() > exp - 300` (5-min buffer).
No external JWT library needed — just `encoding/base64` + `encoding/json`.

## R2: Polling Loop Design Pattern

**Decision**: Use `time.Ticker` with `context.Context` cancellation in a
`select` loop.

**Rationale**: Standard Go pattern for interruptible periodic work. The
`select` on `ticker.C` and `ctx.Done()` ensures clean shutdown on Ctrl+C
(via `signal.NotifyContext`).

**Alternatives considered**:
- `time.Sleep` in a loop: No clean cancellation path during sleep.
- Channel-based custom timer: Over-engineering for this use case.

## R3: Credential Resolution Order

**Decision**: CLI flags → environment variables → interactive prompt.

**Rationale**: Matches the spec clarification (Session 2026-02-26, Q1).
Priority order follows standard CLI conventions (12-factor app env vars,
with flags as highest priority override).

**Implementation**:
1. Check `--email`/`--password` flags (cobra StringVar)
2. If empty, check `KIROSHOP_EMAIL`/`KIROSHOP_PASSWORD` via `os.Getenv`
3. If still empty, prompt interactively (`fmt.Fprint` + `term.ReadPassword`
   for masked input)
4. Error if email is still empty after all three sources

## R4: Stock Detection Logic

**Decision**: Fetch order details first to get `product_id`, then poll
products list and match by ID.

**Rationale**: The `/shop/api/products` endpoint returns all products.
The order's `product_id` field identifies which product to monitor. Stock
is the `stock` field on the matching product (integer, 0 = no stock).

**Alternatives considered**:
- Match by `quota_type` instead of `product_id`: Would match multiple
  products; less precise.
- Allow `--product-id` override: Supported as optional flag for edge cases.

## R5: HTTP Client Configuration

**Decision**: Use `net/http.Client` with 30s timeout per request.

**Rationale**: The existing `internal/client/` package uses `net/http`
directly (see `kiro_usage.go`, `kiro_upload.go`). No need for a third-party
HTTP client. A per-request timeout prevents hanging on network issues
without affecting the long-running polling loop.

**Implementation**: Single `http.Client` instance reused across all calls.
Set `Timeout: 30 * time.Second`. Headers set per-request (Authorization,
Content-Type, User-Agent).

## R6: Error Handling for batch-replace-banned

**Decision**: On replacement failure, log the error and continue polling.

**Rationale**: The API returns structured errors like
`{"detail":"号池库存不足，需要5个，当前可用0个"}` when stock is insufficient.
This can happen due to race conditions (stock consumed by another buyer
between check and replace). The correct behavior is to retry on next cycle.

**Implementation**: Check HTTP status code. On success (200), log result
and exit. On failure, log the `detail` message and continue the polling
loop.
