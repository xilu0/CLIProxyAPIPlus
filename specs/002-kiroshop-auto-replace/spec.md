# Feature Specification: KiroShop Auto-Replace Enhancement

**Feature Branch**: `002-kiroshop-auto-replace`
**Created**: 2026-02-26
**Status**: Draft
**Input**: User description: "增强 kiroshop-replace 命令：自动遍历所有 delivery、替换封号后上传新帐号到服务器、可配置检查间隔"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Auto-Iterate All Deliveries When --delivery Omitted (Priority: P1)

As a user monitoring a KiroShop order, I want the command to automatically check and process **all deliveries** in an order when I don't specify a `--delivery` flag, so I don't have to run the command multiple times for each delivery batch.

**Why this priority**: This is the core usability improvement — currently users must know each delivery ID and run separate commands. Automating this dramatically reduces manual effort for orders with multiple deliveries.

**Independent Test**: Can be tested by running `cpa-client kiroshop-replace --order <id> --email <email> --password <pwd>` without `--delivery` and verifying that all deliveries in the order are processed.

**Acceptance Scenarios**:

1. **Given** an order with 3 deliveries and no `--delivery` flag provided, **When** the command runs, **Then** all 3 deliveries are checked and processed sequentially.
2. **Given** an order with 1 delivery and no `--delivery` flag, **When** the command runs, **Then** it behaves identically to specifying that single delivery ID.
3. **Given** the `--delivery` flag IS provided, **When** the command runs, **Then** only that specific delivery is processed (backward-compatible behavior).
4. **Given** an order with 5 deliveries where delivery 2 has banned accounts and the rest do not, **When** the command runs without `--delivery`, **Then** only delivery 2 triggers the replacement flow; the others are reported as clean.

---

### User Story 2 - Upload Replaced Accounts to Server (Priority: P1)

After banned accounts are detected and new accounts are obtained via replacement, I want the new (unbanned) accounts to be automatically uploaded to a configured server (e.g., `https://ccplus.ai-code.club`), so that the proxy server immediately has access to the fresh credentials.

**Why this priority**: Without this, replacement is only half-done — users would need to manually extract and upload each new account. This closes the automation loop.

**Independent Test**: Can be tested by triggering a replacement on a delivery with banned accounts and verifying that new accounts appear on the target server with correct naming.

**Acceptance Scenarios**:

1. **Given** a delivery with 2 banned accounts that are successfully replaced, **When** replacement completes, **Then** each new account is uploaded to the server using the `upload-kiro` mechanism.
2. **Given** a successful replacement, **When** the account is uploaded, **Then** the upload filename follows the pattern: `kiro-<orderID>-<deliveryID>-<sanitized-email>.json` (e.g., `kiro-1365-1141-user-example.com.json`).
3. **Given** a replacement succeeds but the upload to the server fails, **When** the upload error occurs, **Then** the error is logged with details, and the command continues processing remaining accounts/deliveries (does not abort).
4. **Given** the `--server` flag is provided, **When** accounts are replaced, **Then** they are uploaded to the specified server URL. If `--server` is not provided, no upload is performed.

---

### User Story 3 - Configurable No-Ban Check Interval (Priority: P2)

When no banned accounts are found in a check cycle, I want the command to wait a configurable interval (default 60 seconds) before re-checking, so I can leave the command running as a continuous monitor with appropriate timing for my needs.

**Why this priority**: This enables long-running monitoring without manual re-invocation. The default 60s is a reasonable balance between responsiveness and API load.

**Independent Test**: Can be tested by running the command against an order with no banned accounts and verifying the re-check happens after the configured interval.

**Acceptance Scenarios**:

1. **Given** no banned accounts found in a check cycle and default settings, **When** the check completes, **Then** the command waits 60 seconds before re-checking.
2. **Given** `--check-interval 120s` is specified, **When** no bans are found, **Then** the command waits 120 seconds before the next check.
3. **Given** banned accounts ARE found, **When** the replacement flow triggers, **Then** the next check occurs after the regular `--interval` (existing polling interval for stock monitoring), not the `--check-interval`.
4. **Given** the command is running in continuous monitor mode, **When** the user sends SIGINT/SIGTERM, **Then** the command gracefully stops within the current wait period.

---

### Edge Cases

- What happens when an order has zero deliveries? → Command logs a warning and exits gracefully.
- What happens when the KiroShop API returns an error for one delivery but others are fine? → Error is logged for the failed delivery; processing continues with remaining deliveries.
- What happens when a replaced account's credentials cannot be retrieved? → Error is logged; that account is skipped for upload, processing continues.
- What happens when the server URL is unreachable? → Upload failure is logged with retry suggestion; command continues monitoring.
- What happens when token expires mid-way through processing multiple deliveries? → Token refresh logic (already implemented) triggers before the next API call.
- What happens when `--delivery` is provided alongside `--server`? → Both flags work together: the single specified delivery is processed and replacements are uploaded.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: When `--delivery` is omitted, the system MUST fetch the order details, extract all delivery IDs, and process each delivery sequentially.
- **FR-002**: When `--delivery` is provided, the system MUST process only that specific delivery (preserving current behavior).
- **FR-003**: For each delivery being processed, the system MUST check for banned accounts using the existing ban-check mechanism.
- **FR-004**: When banned accounts are found and successfully replaced, the system MUST identify the new (non-banned) accounts by comparing the account list before and after replacement.
- **FR-005**: Only the **newly replaced accounts** (not original unbanned ones) MUST be uploaded to the server specified by `--server` using the same mechanism as the `upload-kiro` command.
- **FR-006**: The upload filename for each account MUST follow the pattern: `kiro-<orderID>-<deliveryID>-<sanitized-email>.json`, where email is sanitized (lowercase, special chars replaced with `-`).
- **FR-007**: If `--server` is not provided, the system MUST skip the upload step (replacement still proceeds, but no upload).
- **FR-011**: The system MUST accept an `--api-key` flag to authenticate with the management server when uploading accounts. If `--server` is provided but `--api-key` is omitted, the system MUST report an error and abort.
- **FR-008**: The system MUST support a `--check-interval` flag (default: 60 seconds) that controls the wait time between re-checks when no banned accounts are found.
- **FR-009**: The system MUST log clear status messages for each delivery being processed, including delivery ID, number of accounts, ban status, and replacement/upload results.
- **FR-010**: All errors during processing (API failures, upload failures, individual account failures) MUST be logged but MUST NOT halt processing of remaining deliveries or accounts.

### Key Entities

- **Order**: A KiroShop purchase containing one or more deliveries. Has an order ID and product ID.
- **Delivery**: A batch of accounts within an order. Has a delivery ID and a list of account IDs.
- **Account**: An individual Kiro credential associated with a delivery. Has an email, ban status, and credential data.
- **Server**: The target CLIProxyAPI+ management endpoint where replaced accounts are uploaded.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can monitor an entire order (all deliveries) with a single command invocation instead of one command per delivery.
- **SC-002**: Replaced accounts are available on the target server within 30 seconds of replacement completion, without manual intervention.
- **SC-003**: The command can run continuously as a monitor, re-checking at user-defined intervals, without manual re-invocation.
- **SC-004**: Existing single-delivery workflows continue to work identically when `--delivery` is provided (full backward compatibility).
- **SC-005**: Processing errors for individual deliveries or accounts do not prevent the remaining items from being processed (fault isolation).

## Clarifications

### Session 2026-02-26

- Q: Should only newly replaced accounts be uploaded, or all non-banned accounts (original + new)? → A: Only the **new replacement accounts** are uploaded. Original unbanned accounts are already functional and presumably on the server.
- Q: How should the command authenticate with the upload server? → A: A new `--api-key` flag provides the management server API key for upload authentication.

## Assumptions

- The KiroShop API's `GetOrder` endpoint returns all delivery IDs and their associated account IDs in a single response (confirmed from existing code).
- After `BatchReplaceBanned` succeeds, the new accounts can be identified by re-fetching the delivery's account list and comparing with the pre-replacement list (or from the replacement API response).
- The `upload-kiro` mechanism (POST to `/v0/management/auth-files`) is reusable programmatically — no CLI subprocess invocation needed; the upload function can be called directly in Go code.
- The `--server` flag value includes the base URL (e.g., `https://ccplus.ai-code.club`), and the upload path (`/v0/management/auth-files`) is appended internally.
- Account credentials for newly replaced accounts are available via the KiroShop API (the system can fetch the credential details needed for upload).
