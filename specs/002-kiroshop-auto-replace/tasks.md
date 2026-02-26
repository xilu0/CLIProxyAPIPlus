# Tasks: KiroShop Auto-Replace Enhancement

**Input**: Design documents from `/specs/002-kiroshop-auto-replace/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Tests**: Not explicitly requested — test tasks omitted.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: New flag registration and shared data structures

- [x] T001 Add `--check-interval` flag (default 60s, type `time.Duration`) to `kiroshopReplaceCmd` in `cpa-client/cmd/client/main.go`. Declare `kiroshopCheckIntervalFlag` variable alongside existing kiroshop flags.
- [x] T002 Add `KiroShopAccountDetail` struct to `cpa-client/internal/client/kiroshop.go` with fields: `AccountID int`, `Email string`, `RefreshToken string`, `ClientID string`, `ClientSecret string`, `Region string`, `StartURL string`, `Provider string`. Include JSON tags matching KiroShop API snake_case format.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core API method and conversion logic that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T003 Implement `GetAccountDetails(orderID, deliveryID, accountID int) (*KiroShopAccountDetail, error)` method on `KiroShopClient` in `cpa-client/internal/client/kiroshop.go`. This calls `GET /shop/api/orders/{orderID}/accounts/{accountID}` (or appropriate KiroShop endpoint) and returns parsed credential data. Include context-wrapped error handling per Constitution Principle II.
- [x] T004 Implement `ToInternalCredential() KiroInternalCredential` method on `KiroShopAccountDetail` in `cpa-client/internal/client/kiroshop.go`. Converts KiroShop account detail to the upload format: set `Type` to `"kiro"`, `AccessToken` to empty string, `ExpiresAt` to `"2020-01-01T00:00:00Z"` (triggers immediate refresh), `AuthMethod` to `"idc"`. Map remaining fields directly.
- [x] T005 Make `--delivery` flag optional in `cpa-client/cmd/client/main.go`. Remove the `if kiroshopDeliveryFlag == 0 { return fmt.Errorf("--delivery is required") }` validation block from the `kiroshopReplaceCmd` RunE function.
- [x] T006 Add `--server` / `--api-key` validation logic in `kiroshopReplaceCmd` RunE in `cpa-client/cmd/client/main.go`. After flag parsing: if `flagServer != ""` and `flagAPIKey == ""`, return error `"--api-key is required when --server is set"`. Both flags are already global persistent flags on rootCmd — no new flag registration needed.

**Checkpoint**: Foundation ready — flag changes, new struct, new API method, and conversion logic all in place.

---

## Phase 3: User Story 1 - Auto-Iterate All Deliveries (Priority: P1) 🎯 MVP

**Goal**: When `--delivery` is omitted, automatically process all deliveries in the order sequentially.

**Independent Test**: Run `cpa-client kiroshop-replace --order <id> --email <e> --password <p>` without `--delivery` and verify all deliveries are checked.

### Implementation for User Story 1

- [x] T007 [US1] Implement `processDelivery(ctx context.Context, client *KiroShopClient, orderID, deliveryID int, server, apiKey string) (hasBans bool, err error)` function in `cpa-client/internal/client/kiroshop.go`. This function encapsulates the per-delivery logic: (1) call `CheckBan(orderID, deliveryID)`, (2) log ban results with `PrintBanCheckResults`, (3) count banned accounts, (4) if no bans return `(false, nil)`, (5) if bans found, call `BatchReplaceBanned(orderID, deliveryID)`, (6) log replacement result. Return `(true, nil)` on success or `(true, err)` on failure. All errors wrapped with `fmt.Errorf("delivery %d: ...: %w", deliveryID, err)`.
- [x] T008 [US1] Implement `processAllDeliveries(ctx context.Context, client *KiroShopClient, order *KiroShopOrder, server, apiKey string) (anyBans bool, err error)` function in `cpa-client/internal/client/kiroshop.go`. Iterates `order.Deliveries` sequentially. For each delivery: log `"Processing delivery %d (%d accounts)..."`, call `processDelivery`. If processDelivery returns error, log it and continue to next delivery (fault isolation per FR-010). Track whether any delivery had bans. Handle edge case: if `len(order.Deliveries) == 0`, log warning and return `(false, nil)`.
- [x] T009 [US1] Refactor `kiroshopReplaceCmd` RunE in `cpa-client/cmd/client/main.go` to use the new delivery iteration logic. After login and `GetOrder`: (a) if `kiroshopDeliveryFlag > 0`, filter `order.Deliveries` to only the matching delivery (backward-compatible single-delivery mode), (b) if `kiroshopDeliveryFlag == 0`, use all deliveries from order. Log `"Order %d: %d deliveries found"`. Then call `processAllDeliveries` with the (possibly filtered) order.
- [x] T010 [US1] Add logging in `processAllDeliveries` in `cpa-client/internal/client/kiroshop.go` for delivery summary: after iterating all deliveries, log total deliveries processed, total with bans, total clean. Format: `"Summary: %d deliveries processed, %d with bans, %d clean"`.

**Checkpoint**: User Story 1 complete — command processes all deliveries when `--delivery` omitted, single delivery when specified.

---

## Phase 4: User Story 2 - Upload Replaced Accounts to Server (Priority: P1)

**Goal**: After replacement, fetch new account credentials and upload them to the management server.

**Independent Test**: Trigger replacement on a delivery with banned accounts, verify new accounts appear on target server with `kiro-<orderID>-<deliveryID>-<email>.json` naming.

### Implementation for User Story 2

- [x] T011 [US2] Implement `identifyNewAccounts(client *KiroShopClient, orderID, deliveryID int, oldAccountIDs []int) ([]int, error)` function in `cpa-client/internal/client/kiroshop.go`. Re-fetches order via `GetOrder(orderID)`, finds the matching delivery, computes set difference between new `AccountIDs` and `oldAccountIDs`. Returns the list of new account IDs. Wrap errors with context.
- [x] T012 [US2] Implement `generateKiroShopUploadName(orderID, deliveryID int, email string) string` function in `cpa-client/internal/client/kiroshop.go`. Returns `fmt.Sprintf("kiro-%d-%d-%s.json", orderID, deliveryID, sanitizeForFilename(email))`. Reuses the existing `sanitizeForFilename` function from `kiro_upload.go`. If `sanitizeForFilename` is unexported, export it or duplicate the logic (lowercase, replace `@` and special chars with `-`).
- [x] T013 [US2] Implement `uploadNewAccounts(client *KiroShopClient, orderID, deliveryID int, newAccountIDs []int, server, apiKey string) error` function in `cpa-client/internal/client/kiroshop.go`. For each new account ID: (1) call `GetAccountDetails(orderID, deliveryID, accountID)`, (2) convert to `KiroInternalCredential` via `ToInternalCredential()`, (3) generate filename via `generateKiroShopUploadName`, (4) call `UploadKiroCredential(server, apiKey, fileName, cred)`, (5) log success or failure per account. Continue on individual failures (fault isolation). Return nil — errors are logged, not propagated.
- [x] T014 [US2] Integrate upload into `processDelivery` in `cpa-client/internal/client/kiroshop.go`. After successful `BatchReplaceBanned`: (1) save `oldAccountIDs` before replacement (capture from delivery's AccountIDs at function start), (2) call `identifyNewAccounts`, (3) if `server != ""`, call `uploadNewAccounts`. If `server` is empty, skip upload silently (FR-007). Log: `"Fetching new account details..."` before identification, `"Found %d new accounts"` after.
- [x] T015 [US2] Ensure `sanitizeForFilename` is accessible from `kiroshop.go` in `cpa-client/internal/client/kiro_upload.go`. If it's unexported (lowercase `s`), rename to `SanitizeForFilename` or keep it lowercase since both files are in the same `client` package. Verify it's callable from `kiroshop.go` — since both files are in `package client`, no export change is needed if it's already lowercase.

**Checkpoint**: User Story 2 complete — replaced accounts are automatically uploaded with correct naming.

---

## Phase 5: User Story 3 - Configurable Check Interval (Priority: P2)

**Goal**: Continuous monitoring loop with configurable re-check interval when no bans are found.

**Independent Test**: Run command against order with no banned accounts, verify re-check happens after configured interval.

### Implementation for User Story 3

- [x] T016 [US3] Implement `RunKiroShopBanMonitorLoop(ctx context.Context, client *KiroShopClient, order *KiroShopOrder, server, apiKey string, checkInterval, stockInterval time.Duration) error` function in `cpa-client/internal/client/kiroshop.go`. Main monitoring loop: (1) call `processAllDeliveries`, (2) if no bans found, log `"No banned accounts in any delivery. Rechecking in %s..."` and sleep for `checkInterval`, (3) if bans found (and replacement attempted), sleep for `stockInterval` before next cycle, (4) before each cycle, check token expiry via `IsTokenExpiringSoon()` and re-login if needed, (5) handle context cancellation for graceful shutdown via `select` on `ctx.Done()` and `time.After`.
- [x] T017 [US3] Wire `RunKiroShopBanMonitorLoop` into `kiroshopReplaceCmd` RunE in `cpa-client/cmd/client/main.go`. After the initial setup (login, GetOrder, delivery filtering): set up signal handling (SIGINT/SIGTERM → context cancel), then call `RunKiroShopBanMonitorLoop(ctx, ksClient, order, flagServer, flagAPIKey, kiroshopCheckIntervalFlag, kiroshopIntervalFlag)`. Remove or bypass the old `RunKiroShopPollingLoop` call — the new loop replaces it.
- [x] T018 [US3] Handle `--check-ban` flag interaction in `cpa-client/cmd/client/main.go`. If `--check-ban` is set, run a single ban-check cycle (call `processAllDeliveries` once) and exit — do NOT enter the monitoring loop. This preserves the existing one-shot check-ban behavior.

**Checkpoint**: User Story 3 complete — command runs as continuous monitor with configurable intervals.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Edge case handling and output quality

- [x] T019 Validate edge case: order with zero deliveries in `processAllDeliveries` in `cpa-client/internal/client/kiroshop.go`. Ensure the empty deliveries log message is clear: `"Order %d has no deliveries"`.
- [x] T020 Validate edge case: `--delivery` specifies a non-existent delivery ID in `kiroshopReplaceCmd` RunE in `cpa-client/cmd/client/main.go`. After filtering deliveries, if result is empty, return error: `"delivery %d not found in order %d"`.
- [x] T021 Build and smoke test: run `cd cpa-client && go build -o cpa-client .` and verify the binary accepts the new flags (`--check-interval`, and optional `--delivery`). Verify `--help` output shows updated flag descriptions.
- [x] T022 Run `go vet ./...` and `gofmt -l .` in `cpa-client/` to ensure code quality per Constitution Code Quality Standards.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on T001, T002 from Setup — BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Phase 2 completion
- **User Story 2 (Phase 4)**: Depends on Phase 2 completion + T007 from US1 (processDelivery function)
- **User Story 3 (Phase 5)**: Depends on Phase 2 completion + T008 from US1 (processAllDeliveries function)
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Phase 2. No dependencies on other stories.
- **User Story 2 (P1)**: Depends on US1's `processDelivery` function (T007) to integrate upload logic (T014).
- **User Story 3 (P2)**: Depends on US1's `processAllDeliveries` function (T008) for the monitoring loop.

### Within Each User Story

- Models/structs before service logic
- Service functions before CLI wiring
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- T001 and T002 (Phase 1) can run in parallel — different files
- T003 and T004 (Phase 2) can run in parallel — same file but independent functions
- T005 and T006 (Phase 2) can run in parallel — same file but independent code sections
- T011 and T012 (US2) can run in parallel — independent functions
- T019 and T020 (Polish) can run in parallel — different functions/files

---

## Parallel Example: Phase 1

```bash
# These touch different files and can run in parallel:
Task: "T001 - Add --check-interval flag in cmd/client/main.go"
Task: "T002 - Add KiroShopAccountDetail struct in internal/client/kiroshop.go"
```

## Parallel Example: User Story 2

```bash
# These are independent functions and can run in parallel:
Task: "T011 - identifyNewAccounts function"
Task: "T012 - generateKiroShopUploadName function"
# Then sequentially:
Task: "T013 - uploadNewAccounts (depends on T011, T012)"
Task: "T014 - Integrate into processDelivery (depends on T013)"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001–T002)
2. Complete Phase 2: Foundational (T003–T006)
3. Complete Phase 3: User Story 1 (T007–T010)
4. **STOP and VALIDATE**: Test with `--order` only, verify all deliveries processed
5. Build and run smoke test

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → MVP delivery
3. Add User Story 2 → Test with `--server` → Upload automation
4. Add User Story 3 → Test continuous monitoring → Full feature
5. Polish → Edge cases, code quality

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each phase completion
- Stop at any checkpoint to validate story independently
- `sanitizeForFilename` is already in the same `client` package — no export changes needed
- `flagServer` and `flagAPIKey` are global persistent flags — already accessible in kiroshopReplaceCmd RunE
