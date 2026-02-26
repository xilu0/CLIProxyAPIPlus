# Quickstart: KiroShop Account Auto-Replace

## Prerequisites

- `cpa-client` binary built from `cmd/client/main.go`
- Valid KiroShop account (email + password)
- An existing order ID with a delivery ID to replace

## Build

```bash
go build -o cpa-client ./cmd/client
```

## Basic Usage

Replace banned accounts for order 1365, delivery 1198:

```bash
./cpa-client kiroshop-replace \
  --order 1365 \
  --delivery 1198 \
  --email user@example.com \
  --password "your-password"
```

## Using Environment Variables

```bash
export KIROSHOP_EMAIL=user@example.com
export KIROSHOP_PASSWORD=your-password

./cpa-client kiroshop-replace --order 1365 --delivery 1198
```

## Interactive Password Prompt

```bash
./cpa-client kiroshop-replace \
  --order 1365 \
  --delivery 1198 \
  --email user@example.com
# Password will be prompted interactively (masked input)
```

## With Ban Check

Check if accounts are banned before monitoring for replacements:

```bash
./cpa-client kiroshop-replace \
  --order 1365 \
  --delivery 1198 \
  --email user@example.com \
  --check-ban
```

## Custom Polling Interval

Poll every 10 seconds instead of the default 30:

```bash
./cpa-client kiroshop-replace \
  --order 1365 \
  --delivery 1198 \
  --email user@example.com \
  --interval 10s
```

## Pipe Output to Log File

```bash
./cpa-client kiroshop-replace \
  --order 1365 \
  --delivery 1198 \
  --email user@example.com \
  2>&1 | tee -a replace.log
```

## Expected Output

```
[2026-02-26 15:00:00] Logged in as user@example.com (user_id: 138)
[2026-02-26 15:00:00] Order 1365: product_id=3 (1W积分(质保3天))
[2026-02-26 15:00:00] Monitoring stock for product 3, polling every 30s...
[2026-02-26 15:00:00] Poll #1: product 3 stock=0 (all products: 5=0, 3=0, 1=0)
[2026-02-26 15:00:30] Poll #2: product 3 stock=0 (all products: 5=0, 3=0, 1=0)
[2026-02-26 15:01:00] Poll #3: product 3 stock=5 — STOCK AVAILABLE!
[2026-02-26 15:01:00] Replacing banned accounts for delivery 1198...
[2026-02-26 15:01:01] Replacement successful! Exiting.
```

## Stopping

Press `Ctrl+C` to stop polling gracefully:

```
^C
[2026-02-26 16:30:00] Interrupted. Summary: 180 polls over 1h30m0s, no stock found.
```
