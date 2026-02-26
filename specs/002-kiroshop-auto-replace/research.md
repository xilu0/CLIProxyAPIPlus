# Research: KiroShop Auto-Replace Enhancement

**Date**: 2026-02-26
**Branch**: `002-kiroshop-auto-replace`

## Decision 1: How to obtain new account credentials after replacement

**Decision**: Add a new `GetAccountDetails` method to `KiroShopClient` that fetches credential data (refresh_token, client_id, client_secret, region, etc.) for individual accounts by ID.

**Rationale**: The existing `BatchReplaceBanned` API returns only a success/detail string — no credential data. `CheckBan` returns email and accountID but no credentials. After replacement, we need to:
1. Re-fetch the delivery to get the updated account ID list
2. Compare with pre-replacement list to identify new account IDs
3. Call a new endpoint to get each new account's credential details

The KiroShop API likely has an account details endpoint (common pattern for shop APIs), but it's not yet implemented in the client.

**Alternatives considered**:
- Parse BatchReplaceBanned response body more thoroughly → Response is a simple success/detail JSON, not account data
- Use CheckBan on new accounts to get email, then somehow derive credentials → CheckBan only returns email/ban status, not credentials
- Shell out to `cpa-client upload-kiro` subprocess → Breaks Go conventions, fragile, can't pass in-memory data

## Decision 2: Server authentication flags

**Decision**: Reuse existing global `--server` and `--api-key` persistent flags already defined on `rootCmd`.

**Rationale**: These flags are already registered as `PersistentFlags` on the root command and available to all subcommands including `kiroshop-replace`. No new flag definitions needed — just validation logic in the command's RunE.

**Alternatives considered**:
- Add command-specific `--server` and `--api-key` flags → Redundant, would shadow the global flags

## Decision 3: Delivery iteration approach

**Decision**: Use `GetOrder` to fetch all deliveries, then iterate sequentially. The existing `--delivery` flag validation changes from "required" to "optional" (remove the error when 0).

**Rationale**: `GetOrder` already returns `[]KiroShopDelivery` with delivery IDs and account IDs. Sequential processing is simpler and avoids concurrent API rate limiting concerns.

**Alternatives considered**:
- Parallel delivery processing with goroutines → Over-engineered for typical 1-5 deliveries per order; adds concurrency complexity for minimal gain
- Separate API call to list deliveries → `GetOrder` already includes them

## Decision 4: Continuous monitoring loop structure

**Decision**: Replace the existing stock-polling loop with a ban-checking loop. The new loop: check bans → if banned, wait for stock → replace → upload → continue. Add `--check-interval` flag (default 60s) for the no-ban wait period.

**Rationale**: The user's workflow is ban-monitoring focused. The existing stock-polling flow is a subset — when bans are found and stock is needed, the stock check happens naturally within `BatchReplaceBanned` (which fails with "insufficient stock" if unavailable).

**Alternatives considered**:
- Keep stock-polling as primary, add ban-check as secondary → Two competing loops adds complexity
- Run stock-poll and ban-check in parallel → Over-engineered; ban-checking IS the primary flow

## Decision 5: New account identification strategy

**Decision**: Compare delivery account IDs before and after `BatchReplaceBanned`. New accounts = IDs present after replacement that weren't present before.

**Rationale**: `KiroShopDelivery.AccountIDs` provides the list before; re-fetching the order after replacement gives the updated list. Simple set difference identifies new accounts.

**Alternatives considered**:
- Track by email from CheckBan results → Emails of banned accounts are known, but we need the NEW accounts' IDs, not the old ones
- Parse replacement response → Response doesn't include new account details

## Decision 6: Upload filename pattern

**Decision**: `kiro-<orderID>-<deliveryID>-<sanitized-email>.json` using the existing `sanitizeForFilename` function from `kiro_upload.go`.

**Rationale**: Includes order and delivery context for traceability. Reuses existing sanitization logic. Consistent with the `kiro-<provider>-<email>.json` pattern from upload-kiro.

**Alternatives considered**:
- `kiro-<email>.json` (simpler) → Loses order/delivery context, harder to trace
- Include account ID → Less human-readable than email
