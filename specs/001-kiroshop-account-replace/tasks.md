# Tasks: KiroShop Account Auto-Replace

**Input**: Design documents from `/specs/001-kiroshop-account-replace/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Tests**: Tests are included as they align with Constitution Principle IV (Testing Discipline).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup

**Purpose**: Define all data types and the KiroShop API client skeleton

- [x] T001 Define all KiroShop API request/response types (LoginRequest, LoginResponse, LoginUser, Product, WholesaleRule, Order, Delivery, BatchReplaceRequest, CheckBanResponse, BanCheckResult) in internal/client/kiroshop.go
- [x] T002 Define KiroShopClient struct with fields: baseURL, httpClient, token, tokenExpiry, email, password in internal/client/kiroshop.go
- [x] T003 Implement NewKiroShopClient constructor that accepts email, password and returns configured KiroShopClient in internal/client/kiroshop.go

**Checkpoint**: All types compiled, client struct ready for method implementations

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core HTTP methods that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Implement KiroShopClient.Login() method — POST /shop/api/auth/login, parse JWT token, extract expiry from claims (base64 decode middle segment), store token and tokenExpiry in internal/client/kiroshop.go
- [x] T005 Implement KiroShopClient.doRequest() private helper — sets Authorization header, Content-Type, User-Agent; returns *http.Response with wrapped errors in internal/client/kiroshop.go
- [x] T006 Implement KiroShopClient.GetProducts() method — GET /shop/api/products, returns []Product in internal/client/kiroshop.go
- [x] T007 Implement KiroShopClient.GetOrder(orderID int) method — GET /shop/api/orders/{order_id}, returns Order in internal/client/kiroshop.go
- [x] T008 Implement KiroShopClient.IsTokenExpiringSoon() method — returns true when time.Now().Unix() > tokenExpiry - 300 in internal/client/kiroshop.go
- [x] T009 [P] Write table-driven tests for Login (success, invalid creds, server error) using httptest.NewServer in internal/client/kiroshop_test.go
- [x] T010 [P] Write table-driven tests for GetProducts (empty list, products with stock, products without stock) using httptest.NewServer in internal/client/kiroshop_test.go
- [x] T011 [P] Write table-driven tests for GetOrder (valid order with deliveries, order not found) using httptest.NewServer in internal/client/kiroshop_test.go
- [x] T012 [P] Write tests for IsTokenExpiringSoon (expired, about to expire, valid) in internal/client/kiroshop_test.go

**Checkpoint**: Foundation ready — all API methods work, tests pass. User story implementation can begin.

---

## Phase 3: User Story 1 - Auto-Replace Banned Account (Priority: P1) 🎯 MVP

**Goal**: User runs a single command that logs in, polls stock, and replaces banned accounts automatically when stock becomes available.

**Independent Test**: Run `cpa-client kiroshop-replace --order 1365 --delivery 1198 --email user@example.com --password pass` — system logs in, polls, replaces on stock, exits.

### Implementation for User Story 1

- [x] T013 [US1] Implement KiroShopClient.BatchReplaceBanned(orderID, deliveryID int) method — POST /shop/api/orders/{order_id}/batch-replace-banned with {"delivery_id": N}, return success bool and detail string in internal/client/kiroshop.go
- [x] T014 [US1] Implement ResolveCredentials(flagEmail, flagPassword string) function — resolve from flags → env vars (KIROSHOP_EMAIL, KIROSHOP_PASSWORD) → interactive prompt (term.ReadPassword for masked input) in internal/client/kiroshop.go
- [x] T015 [US1] Implement FindProductStock(products []Product, productID int) function — find matching product by ID, return stock count; return -1 if not found in internal/client/kiroshop.go
- [x] T016 [US1] Implement RunPollingLoop(ctx context.Context, client *KiroShopClient, orderID, deliveryID, productID, intervalSec int) function — ticker-based polling loop with select on ctx.Done() and ticker.C; checks stock, calls BatchReplaceBanned on stock > 0; logs each cycle; re-auths when token expiring; exits on success, retries on replace failure in internal/client/kiroshop.go
- [x] T017 [US1] Register kiroshop-replace cobra command in cmd/client/main.go — define flags (--order int, --delivery int, --email string, --password string, --interval duration default 30s, --product-id int default 0, --check-ban bool default false), wire RunE to call ResolveCredentials → NewKiroShopClient → Login → GetOrder → RunPollingLoop
- [x] T018 [US1] [P] Write table-driven tests for BatchReplaceBanned (success, insufficient stock error, server error) using httptest.NewServer in internal/client/kiroshop_test.go
- [x] T019 [US1] [P] Write tests for ResolveCredentials (flags provided, env vars provided, both empty triggers error in non-TTY) in internal/client/kiroshop_test.go
- [x] T020 [US1] [P] Write tests for FindProductStock (product found with stock, product found no stock, product not found) in internal/client/kiroshop_test.go

**Checkpoint**: User Story 1 fully functional — user can run kiroshop-replace and get automated stock monitoring + replacement. This is the MVP.

---

## Phase 4: User Story 2 - Optional Ban Check (Priority: P2)

**Goal**: When `--check-ban` is provided, check all accounts in the delivery for ban status before starting the polling loop.

**Independent Test**: Run with `--check-ban` flag — system displays ban status summary, then proceeds or exits based on results.

### Implementation for User Story 2

- [x] T021 [US2] Implement KiroShopClient.CheckBan(orderID, deliveryID int) method — POST /shop/api/orders/{order_id}/check-ban with {"delivery_id": N}, return CheckBanResponse in internal/client/kiroshop.go
- [x] T022 [US2] Implement PrintBanCheckResults(results []BanCheckResult) function — format and print ban check results as a summary table (email, status, banned, detail excerpt) to stdout in internal/client/kiroshop.go
- [x] T023 [US2] Integrate ban check into kiroshop-replace command flow in cmd/client/main.go — after Login and GetOrder, if --check-ban is set, call CheckBan; if no banned accounts found, print message and exit; otherwise print summary and proceed to polling loop
- [x] T024 [US2] [P] Write table-driven tests for CheckBan (all banned, none banned, mixed, server error) using httptest.NewServer in internal/client/kiroshop_test.go
- [x] T025 [US2] [P] Write tests for PrintBanCheckResults output formatting (verify output contains expected email and status strings) in internal/client/kiroshop_test.go

**Checkpoint**: User Story 2 complete — `--check-ban` flag works independently. Can be combined with US1 flow.

---

## Phase 5: User Story 3 - Graceful Session & Interruption (Priority: P3)

**Goal**: Command handles Ctrl+C gracefully and re-authenticates automatically when JWT token expires.

**Independent Test**: Run command, send Ctrl+C — system prints summary and exits cleanly. Run for extended period — system re-authenticates without interruption.

### Implementation for User Story 3

- [x] T026 [US3] Add signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) to kiroshop-replace command in cmd/client/main.go — pass context to RunPollingLoop
- [x] T027 [US3] Add re-authentication logic to RunPollingLoop — at start of each poll cycle, check IsTokenExpiringSoon(); if true, call Login() again and log re-auth event in internal/client/kiroshop.go
- [x] T028 [US3] Add exit summary to RunPollingLoop — when context is cancelled, print summary (total polls, elapsed time, last stock status) before returning in internal/client/kiroshop.go
- [x] T029 [US3] [P] Write test for re-authentication trigger — mock server returns new token on second login, verify client uses new token in internal/client/kiroshop_test.go

**Checkpoint**: All user stories complete — command is production-ready with graceful shutdown and session management.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final validation and quality improvements

- [x] T030 [P] Verify go vet ./cmd/client/... ./internal/client/... passes with zero findings
- [x] T031 [P] Verify go test -race ./internal/client/... passes
- [x] T032 Run quickstart.md validation — build cpa-client, verify --help output includes kiroshop-replace subcommand with correct flags and descriptions
- [x] T033 Verify error wrapping — all error returns in kiroshop.go use fmt.Errorf("context: %w", err) pattern per Constitution Principle II

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 — BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Phase 2 — core MVP
- **User Story 2 (Phase 4)**: Depends on Phase 2 — can run in parallel with US1
- **User Story 3 (Phase 5)**: Depends on Phase 3 (adds to RunPollingLoop and main.go command)
- **Polish (Phase 6)**: Depends on all user stories

### Within Each User Story

- Implementation methods before command wiring
- Tests marked [P] can run in parallel with each other
- Command integration (main.go) depends on client methods

### Parallel Opportunities

- T009, T010, T011, T012 can all run in parallel (independent test files)
- T018, T019, T020 can all run in parallel (independent test functions)
- T024, T025 can run in parallel
- T030, T031 can run in parallel
- US1 and US2 implementation can proceed in parallel after Phase 2

---

## Parallel Example: Phase 2 Tests

```bash
# Launch all foundational tests in parallel:
Task: "Write tests for Login in internal/client/kiroshop_test.go"
Task: "Write tests for GetProducts in internal/client/kiroshop_test.go"
Task: "Write tests for GetOrder in internal/client/kiroshop_test.go"
Task: "Write tests for IsTokenExpiringSoon in internal/client/kiroshop_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (types + client struct)
2. Complete Phase 2: Foundational (Login, GetProducts, GetOrder, tests)
3. Complete Phase 3: User Story 1 (BatchReplace, polling loop, command registration)
4. **STOP and VALIDATE**: Build and test with a real order
5. Deploy if ready — core functionality works

### Incremental Delivery

1. Setup + Foundational → Types and API methods ready
2. Add User Story 1 → Test with real order → Deploy (MVP!)
3. Add User Story 2 → Test --check-ban flag → Deploy
4. Add User Story 3 → Test Ctrl+C and long-running → Deploy
5. Each story adds value without breaking previous stories

---

## Notes

- [P] tasks = different files or independent functions, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story is independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- All files go into existing directories (no new directory creation needed)
