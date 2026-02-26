# Feature Specification: KiroShop Account Auto-Replace

**Feature Branch**: `001-kiroshop-account-replace`
**Created**: 2026-02-26
**Status**: Draft
**Input**: User description: "Add subcommand to cmd/client/main.go that logs into kiroshop.xyz account management system, continuously monitors inventory, and automatically replaces banned accounts for specified order delivery batches"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Auto-Replace Banned Account for a Delivery Batch (Priority: P1)

As a user who has discovered that accounts in a delivery batch have been banned,
I want to run a single command that monitors inventory and automatically replaces
the banned accounts as soon as stock becomes available, so that I can restore
service without manual monitoring.

**Why this priority**: This is the core use case -- the primary reason for running
the command. When an account gets banned, the user needs replacement accounts as
soon as stock is available. Automating this eliminates constant manual checking.

**Independent Test**: Can be fully tested by running the command with a valid
order ID and delivery ID. The command logs in, polls inventory, and when stock
appears, triggers the replacement API. Delivers immediate value by automating
the most common workflow.

**Acceptance Scenarios**:

1. **Given** valid credentials and a valid order ID + delivery ID,
   **When** the user runs the replace command,
   **Then** the system logs in, starts polling inventory at a configurable interval,
   and displays the current stock status on each poll cycle.

2. **Given** the system is polling and stock becomes available (stock > 0 for the
   matching product type),
   **When** the stock is detected,
   **Then** the system immediately calls the batch-replace API for the specified
   delivery, displays the result, and exits successfully.

3. **Given** the system is polling and stock remains at 0,
   **When** each poll cycle completes,
   **Then** the system logs the current stock status and continues polling.

4. **Given** the batch-replace API returns an error (e.g., insufficient stock),
   **When** the replacement attempt fails,
   **Then** the system logs the error and continues polling for more stock
   rather than exiting.

---

### User Story 2 - Optional Ban Check Before Replacement (Priority: P2)

As a user who is unsure which delivery batches in an order have banned accounts,
I want an option to check all deliveries in an order for banned accounts before
attempting replacement, so that I can identify all affected batches.

**Why this priority**: This is an enhancement to the primary flow. By default,
running the command implies the account is already known to be banned (the most
common scenario). This optional check adds flexibility for uncertain situations.

**Independent Test**: Can be tested by running the command with the `--check-ban`
flag. The system queries the check-ban API for the specified order and reports
which accounts are banned across all deliveries.

**Acceptance Scenarios**:

1. **Given** the user provides `--check-ban` flag with an order ID,
   **When** the command starts,
   **Then** the system first calls the check-ban API for the specified delivery
   and displays a summary of banned vs. active accounts.

2. **Given** the ban check reveals banned accounts in the specified delivery,
   **When** the check completes,
   **Then** the system proceeds with the normal inventory monitoring and
   replacement flow.

3. **Given** the ban check reveals no banned accounts in the specified delivery,
   **When** the check completes,
   **Then** the system informs the user that no banned accounts were found and
   exits (no replacement needed).

---

### User Story 3 - Graceful Session and Interruption Handling (Priority: P3)

As a user running a long-lived polling process, I want the command to handle
interruptions gracefully and maintain a valid session throughout, so that
the process is reliable and can be stopped cleanly.

**Why this priority**: Reliability concern -- the polling may run for hours.
Token expiry and graceful shutdown are important for a good user experience
but secondary to core functionality.

**Independent Test**: Can be tested by running the command and sending an
interrupt signal (Ctrl+C). The command should stop cleanly with a summary.

**Acceptance Scenarios**:

1. **Given** the command is actively polling,
   **When** the user sends an interrupt signal (Ctrl+C),
   **Then** the system stops polling, displays a summary of what happened,
   and exits cleanly.

2. **Given** the JWT token is about to expire during a long polling session,
   **When** the token nears expiry,
   **Then** the system re-authenticates automatically and continues polling
   without interruption.

---

### Edge Cases

- What happens when login credentials are invalid? The system MUST display
  a clear error message and exit immediately.
- What happens when the order ID does not exist or does not belong to the
  user? The system MUST display the API error and exit.
- What happens when the delivery ID does not belong to the specified order?
  The system MUST display the API error and exit.
- What happens when the network is temporarily unavailable during polling?
  The system MUST retry on the next poll cycle rather than crashing.
- What happens when the product associated with the order has no stock field
  or is not found in the products list? The system MUST log a warning and
  continue polling all products.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a new `kiroshop-replace` subcommand in the
  `cpa-client` CLI tool
- **FR-002**: System MUST accept required parameters: `--order` (order ID),
  `--delivery` (delivery ID), `--email` (kiroshop login email),
  `--password` (kiroshop login password). Credentials MUST be resolvable
  from three sources in priority order: (1) CLI flags, (2) environment
  variables (`KIROSHOP_EMAIL`, `KIROSHOP_PASSWORD`), (3) interactive
  terminal prompt (password input MUST be masked). If password is missing
  from all three sources, the system MUST prompt interactively
- **FR-003**: System MUST accept optional parameters: `--check-ban` (boolean,
  default false), `--interval` (polling interval, default 30 seconds),
  `--product-id` (specific product ID to monitor, default: auto-detect
  from order's product_id)
- **FR-004**: System MUST authenticate with the kiroshop API using
  email/password and maintain the JWT token throughout the session
- **FR-005**: System MUST continuously poll the products endpoint at the
  configured interval to check for available stock
- **FR-006**: System MUST call the batch-replace-banned endpoint with the
  specified delivery_id when stock is detected
- **FR-007**: System MUST optionally call the check-ban endpoint when
  `--check-ban` is enabled, before starting the polling loop
- **FR-008**: System MUST display status updates as one new log line per poll
  cycle (verbose log style), including current stock levels, time since start,
  and poll count. Significant events (login success, stock detected, replacement
  result, errors) MUST also print as distinct log lines. This format supports
  piping output to log files
- **FR-009**: System MUST handle Ctrl+C gracefully with context cancellation
- **FR-010**: System MUST re-authenticate if the JWT token expires during
  a long-running polling session

### Key Entities

- **KiroShop Session**: Represents an authenticated session with the kiroshop
  API. Contains JWT token, user ID, email, and token expiry time.
- **Product**: Represents an item in the kiroshop inventory. Key attributes:
  id, name, quota_type, stock, price, warranty_hours.
- **Order**: Represents a purchase order. Key attributes: id, order_no,
  product_id, quantity, delivered_count, status, deliveries.
- **Delivery**: Represents a delivery batch within an order. Key attributes:
  id, order_id, account_ids, account_data (with email, status, refresh_token,
  client_id, client_secret).
- **Ban Check Result**: Represents the result of checking account ban status.
  Key attributes: email, status, banned (boolean), detail, account_id.

## Clarifications

### Session 2026-02-26

- Q: How should credentials (email/password) be provided? → A: CLI flags + environment variables + interactive prompt when missing (Option C)
- Q: How verbose should polling output be? → A: Print a new line every poll cycle (verbose log style, good for piping to files)

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: User can start the monitoring process with a single command
  and no manual intervention until replacement succeeds
- **SC-002**: System detects stock availability within one polling interval
  of it becoming available
- **SC-003**: System successfully triggers account replacement within 5 seconds
  of detecting available stock
- **SC-004**: System runs reliably for at least 24 hours of continuous polling
  without crashing or losing session
- **SC-005**: User receives clear, actionable status messages at each step
  (login, polling, stock found, replacement result)
- **SC-006**: When `--check-ban` is used, ban status for all accounts in
  the delivery is displayed within 30 seconds

### Assumptions

- The kiroshop API at `https://kiroshop.xyz` is the fixed base URL (not
  configurable -- this is a specific service)
- Login uses email/password returning a JWT token
- The JWT token is passed as `Authorization: Bearer <token>` header
- Product stock is checked via the products listing endpoint (returns all products)
- The product to monitor is determined by the order's `product_id` field
  (fetched via the order detail endpoint)
- Account replacement uses the batch-replace-banned endpoint with delivery_id
- Ban checking uses the check-ban endpoint with delivery_id
- Default polling interval of 30 seconds balances responsiveness with
  API rate limiting concerns
