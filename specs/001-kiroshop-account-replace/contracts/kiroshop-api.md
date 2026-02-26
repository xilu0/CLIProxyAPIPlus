# KiroShop API Contract

Base URL: `https://kiroshop.xyz`

## POST /shop/api/auth/login

Authenticate and obtain JWT token.

**Request**:
```json
{"email": "user@example.com", "password": "secret"}
```

**Response (200)**:
```json
{
  "success": true,
  "token": "eyJ...",
  "user": {"id": 138, "email": "user@example.com"}
}
```

**Headers**: `Content-Type: application/json`

---

## GET /shop/api/products

List all products with current stock levels.

**Headers**: `Authorization: Bearer <token>`

**Response (200)**:
```json
[
  {
    "id": 3,
    "name": "1W积分(质保3天)",
    "quota_type": "10k",
    "price": 20.0,
    "stock": 0,
    "sold": 753,
    "warranty_hours": 72,
    "enabled": 1,
    "wholesale_rules": [{"min_qty": 10, "price": 17}]
  }
]
```

---

## GET /shop/api/orders/{order_id}

Get order details including deliveries.

**Headers**: `Authorization: Bearer <token>`

**Response (200)**:
```json
{
  "id": 1365,
  "order_no": "SO17719807717807E4",
  "product_id": 3,
  "quantity": 10,
  "delivered_count": 7,
  "status": "paid",
  "product_name": "1W积分(质保3天)",
  "quota_type": "10k",
  "warranty_hours": 72,
  "deliveries": [
    {
      "id": 1198,
      "order_id": 1365,
      "account_ids": [5059, 5055]
    }
  ]
}
```

---

## POST /shop/api/orders/{order_id}/batch-replace-banned

Replace banned accounts in a delivery batch with new ones from stock.

**Headers**: `Authorization: Bearer <token>`, `Content-Type: application/json`

**Request**:
```json
{"delivery_id": 1141}
```

**Response (200)**: Success (replacement completed)

**Response (4xx)**: Error
```json
{"detail": "号池库存不足，需要5个，当前可用0个"}
```

---

## POST /shop/api/orders/{order_id}/check-ban

Check ban status for all accounts in a delivery batch.

**Headers**: `Authorization: Bearer <token>`, `Content-Type: application/json`

**Request**:
```json
{"delivery_id": 1141}
```

**Response (200)**:
```json
{
  "success": true,
  "results": [
    {
      "email": "atlel7862@outlook.com",
      "status": "banned",
      "status_code": 403,
      "banned": true,
      "detail": "{\"message\":\"...\",\"reason\":\"TEMPORARILY_SUSPENDED\"}",
      "account_id": 4036,
      "subscription_url": "https://d-906603bb47.awsapps.com/start/"
    }
  ]
}
```
