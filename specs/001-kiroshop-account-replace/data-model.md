# Data Model: KiroShop Account Auto-Replace

## Entities

### LoginRequest

| Field    | Type   | Required | Description           |
|----------|--------|----------|-----------------------|
| email    | string | yes      | KiroShop login email  |
| password | string | yes      | KiroShop login password |

### LoginResponse

| Field   | Type        | Required | Description              |
|---------|-------------|----------|--------------------------|
| success | bool        | yes      | Whether login succeeded  |
| token   | string      | yes      | JWT bearer token         |
| user    | LoginUser   | yes      | Authenticated user info  |

### LoginUser

| Field | Type   | Required | Description    |
|-------|--------|----------|----------------|
| id    | int    | yes      | User ID        |
| email | string | yes      | User email     |

### Product

| Field           | Type              | Required | Description                    |
|-----------------|-------------------|----------|--------------------------------|
| id              | int               | yes      | Product ID                     |
| name            | string            | yes      | Product display name           |
| quota_type      | string            | yes      | Quota category (e.g., "10k")   |
| price           | float64           | yes      | Unit price                     |
| stock           | int               | yes      | Current available stock        |
| sold            | int               | yes      | Total units sold               |
| warranty_hours  | int               | yes      | Warranty period in hours       |
| enabled         | int               | yes      | Whether product is active      |
| wholesale_rules | []WholesaleRule   | no       | Volume discount rules          |

### WholesaleRule

| Field   | Type    | Required | Description             |
|---------|---------|----------|-------------------------|
| min_qty | int     | yes      | Minimum quantity         |
| price   | float64 | yes      | Discounted unit price    |

### Order

| Field                  | Type       | Required | Description                    |
|------------------------|------------|----------|--------------------------------|
| id                     | int        | yes      | Order ID                       |
| order_no               | string     | yes      | Order number                   |
| user_id                | int        | yes      | Owner user ID                  |
| product_id             | int        | yes      | Associated product ID          |
| quantity               | int        | yes      | Ordered quantity               |
| delivered_count        | int        | yes      | Number delivered so far        |
| total_price            | float64    | yes      | Total order price              |
| status                 | string     | yes      | Order status (e.g., "paid")    |
| product_name           | string     | yes      | Product name snapshot          |
| quota_type             | string     | yes      | Product quota type snapshot    |
| warranty_hours         | int        | yes      | Warranty hours snapshot        |
| deliveries             | []Delivery | yes      | Delivery batches               |

### Delivery

| Field       | Type  | Required | Description                     |
|-------------|-------|----------|---------------------------------|
| id          | int   | yes      | Delivery batch ID               |
| order_id    | int   | yes      | Parent order ID                 |
| account_ids | []int | yes      | IDs of accounts in this batch   |

### BatchReplaceRequest

| Field       | Type | Required | Description                    |
|-------------|------|----------|--------------------------------|
| delivery_id | int  | yes      | Delivery batch to replace      |

### BatchReplaceResponse (error case)

| Field  | Type   | Required | Description                     |
|--------|--------|----------|---------------------------------|
| detail | string | yes      | Error message from the API      |

### CheckBanRequest

| Field       | Type | Required | Description                    |
|-------------|------|----------|--------------------------------|
| delivery_id | int  | yes      | Delivery batch to check        |

### CheckBanResponse

| Field   | Type              | Required | Description              |
|---------|-------------------|----------|--------------------------|
| success | bool              | yes      | Whether check succeeded  |
| results | []BanCheckResult  | yes      | Per-account ban status   |

### BanCheckResult

| Field            | Type   | Required | Description                        |
|------------------|--------|----------|------------------------------------|
| email            | string | yes      | Account email                      |
| status           | string | yes      | Account status (e.g., "banned")    |
| banned           | bool   | yes      | Whether account is banned          |
| status_code      | int    | yes      | HTTP status from provider check    |
| detail           | string | no       | Detailed ban reason JSON           |
| account_id       | int    | yes      | Account ID in the system           |
| subscription_url | string | no       | AWS SSO subscription URL           |

## State Transitions

### Polling Loop States

```
START → LOGIN → FETCH_ORDER → [CHECK_BAN] → POLL_STOCK → REPLACE → EXIT
                                                 ↑            |
                                                 └────────────┘
                                              (on failure: retry)
```

- **START**: Parse flags, resolve credentials
- **LOGIN**: Authenticate with KiroShop API, obtain JWT
- **FETCH_ORDER**: Get order details to determine product_id
- **CHECK_BAN** (optional): If `--check-ban`, check delivery ban status
- **POLL_STOCK**: Periodically check products for stock > 0
- **REPLACE**: Call batch-replace-banned when stock detected
- **EXIT**: On successful replacement or user interrupt

### Re-authentication Trigger

When `time.Now().Unix() > jwt_exp - 300`, re-authenticate before next
API call. This is checked at the start of each poll cycle.
