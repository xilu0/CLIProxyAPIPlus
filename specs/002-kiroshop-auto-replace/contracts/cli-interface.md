# CLI Contract: kiroshop-replace Enhanced

## Command Signature

```
cpa-client kiroshop-replace \
  --order <int>                    # (required) Order ID
  [--delivery <int>]               # (optional) Specific delivery ID; omit to process all
  --email <string>                 # KiroShop login email (or KIROSHOP_EMAIL env)
  --password <string>              # KiroShop login password (or KIROSHOP_PASSWORD env)
  [--interval <duration>]          # Stock polling interval (default: 30s)
  [--check-interval <duration>]    # Ban re-check interval when no bans found (default: 60s)
  [--product-id <int>]             # Product ID (default: auto-detect)
  [--check-ban]                    # Check ban status before monitoring
  [--server <string>]              # Management server URL for account upload
  [--api-key <string>]             # Management server API key (required if --server set)
```

## Flag Changes from Current

| Flag | Before | After |
|------|--------|-------|
| `--delivery` | Required (error if 0) | Optional (0 = all deliveries) |
| `--check-interval` | N/A | New flag, default 60s |
| `--server` | Global, unused by this cmd | Global, now used for upload |
| `--api-key` | Global, unused by this cmd | Global, now used for upload auth |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success (all deliveries processed, or clean exit via signal) |
| 1 | Fatal error (invalid flags, login failure, order not found) |

## Output Contract (stderr)

All status messages go to stderr. Format:

```
[2026-02-26 15:04:05] Logged in as user@example.com
[2026-02-26 15:04:05] Order 1365: 3 deliveries found
[2026-02-26 15:04:05] Processing delivery 1141 (5 accounts)...
[2026-02-26 15:04:06] Delivery 1141: 2 banned, 3 clean
[2026-02-26 15:04:06] Replacing banned accounts for delivery 1141...
[2026-02-26 15:04:07] Replacement successful for delivery 1141
[2026-02-26 15:04:07] Fetching new account details...
[2026-02-26 15:04:08] Uploading kiro-1365-1141-newuser-example.com.json to https://ccplus.ai-code.club...
[2026-02-26 15:04:08] Upload successful: kiro-1365-1141-newuser-example.com.json
[2026-02-26 15:04:08] Processing delivery 1142 (3 accounts)...
[2026-02-26 15:04:09] Delivery 1142: 0 banned, 3 clean
[2026-02-26 15:04:09] No banned accounts in any delivery. Rechecking in 60s...
```

## Validation Rules

1. `--order` must be > 0 (required)
2. `--delivery` is optional; if > 0, only that delivery is processed
3. If `--server` is set, `--api-key` must also be set (error otherwise)
4. If `--server` is not set, upload is silently skipped
5. `--check-interval` must be a valid Go duration (e.g., 30s, 1m, 2m30s)
