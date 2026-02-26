# Data Model: KiroShop Auto-Replace Enhancement

**Date**: 2026-02-26
**Branch**: `002-kiroshop-auto-replace`

## Existing Entities (No Changes)

### KiroShopOrder
- `ID` (int): Order identifier
- `ProductID` (int): Associated product
- `Deliveries` ([]KiroShopDelivery): Delivery batches in this order

### KiroShopDelivery
- `ID` (int): Delivery batch identifier
- `OrderID` (int): Parent order
- `AccountIDs` ([]int): Account IDs in this delivery

### KiroShopBanResult
- `Email` (string): Account email
- `AccountID` (int): Account identifier
- `Banned` (bool): Whether account is banned
- `Status` (string): Human-readable status
- `StatusCode` (int): Numeric status code

### KiroInternalCredential (upload format)
- `Type` (string): Always "kiro"
- `RefreshToken` (string): OAuth refresh token
- `ClientID` (string): OAuth client ID
- `ClientSecret` (string): OAuth client secret
- `Region` (string): AWS region
- `StartURL` (string): AWS SSO start URL
- `Provider` (string): Provider name
- `Email` (string): Account email

## New Entity

### KiroShopAccountDetail
New struct to hold credential data fetched from KiroShop for individual accounts.

- `AccountID` (int): Account identifier
- `Email` (string): Account email
- `RefreshToken` (string): OAuth refresh token
- `ClientID` (string): OAuth client ID
- `ClientSecret` (string): OAuth client secret
- `Region` (string): AWS region
- `StartURL` (string): AWS SSO start URL
- `Provider` (string): Provider name (e.g., "idc")

**Relationships**:
- Belongs to a KiroShopDelivery (via AccountID membership in AccountIDs)
- Converts to KiroInternalCredential for upload

## State Transitions

### Per-Delivery Processing State
```
PENDING → CHECKING_BAN → [CLEAN | HAS_BANS]
  CLEAN → (wait check-interval) → CHECKING_BAN
  HAS_BANS → REPLACING → [REPLACED | REPLACE_FAILED]
    REPLACED → FETCHING_NEW_ACCOUNTS → UPLOADING → DONE
    REPLACE_FAILED → (log error) → DONE (for this delivery)
```

### Command-Level State
```
INIT → FETCHING_ORDER → ITERATING_DELIVERIES → WAITING → ITERATING_DELIVERIES → ...
  (loop continues until SIGINT/SIGTERM)
```
