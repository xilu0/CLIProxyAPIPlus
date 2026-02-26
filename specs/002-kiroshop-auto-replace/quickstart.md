# Quickstart: KiroShop Auto-Replace Enhancement

## What This Feature Does

Enhances `cpa-client kiroshop-replace` with three capabilities:
1. **Auto-iterate deliveries** — omit `--delivery` to process all deliveries in an order
2. **Auto-upload replacements** — new accounts are uploaded to a management server after replacement
3. **Continuous monitoring** — configurable interval for re-checking when no bans are found

## Usage Examples

### Monitor all deliveries in an order (new behavior)
```bash
cpa-client kiroshop-replace \
  --order 1365 \
  --email user@example.com \
  --password MyPass123 \
  --server https://ccplus.ai-code.club \
  --api-key my-management-api-key \
  --check-interval 120s
```

### Monitor a specific delivery (backward-compatible)
```bash
cpa-client kiroshop-replace \
  --order 1365 \
  --delivery 1141 \
  --email user@example.com \
  --password MyPass123 \
  --server https://ccplus.ai-code.club \
  --api-key my-management-api-key
```

### Check bans only, no upload (no --server)
```bash
cpa-client kiroshop-replace \
  --order 1365 \
  --email user@example.com \
  --password MyPass123 \
  --check-ban
```

## Key Files to Modify

| File | Change |
|------|--------|
| `cmd/client/main.go` | Add `--check-interval` flag, make `--delivery` optional, add server/api-key validation, refactor RunE |
| `internal/client/kiroshop.go` | Add `GetAccountDetails` method, add `processAllDeliveries` loop, add `processDelivery` function |
| `internal/client/kiro_upload.go` | No changes needed — `UploadKiroCredential` is reused as-is |

## Build & Test

```bash
# Build
cd cpa-client && go build -o cpa-client .

# Run tests
go test ./...
```
