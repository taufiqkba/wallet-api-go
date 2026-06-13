# Wallet API Documentation

## Authentication

### 1. Register

Create a new user account in the system.

**Endpoint:** `POST http://localhost:8080/register`

**Headers:**

```
Content-Type: application/json
```

**Request Body:**

```json
{
  "name": "yakuza",
  "email": "yakuza@test.com",
  "password": "yakuza123"
}
```

**Response Body:**

```json
{
  "id": "c2602dd4-ce1a-4af8-83ba-91d8ecfeca0c",
  "name": "yakuza",
  "email": "yakuza@test.com",
  "created_at": "2026-06-13T08:00:18.9719699Z"
}
```

**Status Code:** `201 Created`

---

### 2. Login

Authenticate a user and retrieve JWT token for subsequent requests.

**Endpoint:** `POST http://localhost:8080/login`

**Headers:**

```
Content-Type: application/json
```

**Request Body:**

```json
{
  "email": "yakuza@test.com",
  "password": "yakuza123"
}
```

**Response Body:**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJlbWFpbCI6Inlha3V6YUB0ZXN0LmNvbSIsImV4cCI6MTc4MTQyNDA1MSwiaWF0IjoxNzgxMzM3NjUxLCJ1c2VyX2lkIjoiYzI2MDJkZDQtY2UxYS00YWY4LTgzYmEtOTFkOGVjZmVjYTBjIn0.WhVBznbtmdzpuybIOV8Uo06p4e3jttgDKEyGcw8f2vw"
}
```

**Status Code:** `200 OK`

---

## Wallet Management

### 3. Get Balance

Retrieve the current wallet balance for the authenticated user.

**Endpoint:** `GET http://localhost:8080/wallet/balance`

**Headers:**

```
Authorization: Bearer {token}
```

**Response Body:**

```json
{
  "id": "6e6d88c0-4930-4ddd-8bcb-e8aa8ec89e71",
  "user_id": "c2602dd4-ce1a-4af8-83ba-91d8ecfeca0c",
  "balance": 0,
  "created_at": "2026-06-13T15:00:19.0336+07:00",
  "updated_at": "2026-06-13T15:00:19.0336+07:00"
}
```

**Status Code:** `200 OK`

---

### 4. Deposit

Add funds to the wallet.

**Endpoint:** `POST http://localhost:8080/wallet/deposit`

**Headers:**

```
Content-Type: application/json
Authorization: Bearer {token}
```

**Request Body:**

```json
{
  "reference_id": "dep-001",
  "amount": 100000
}
```

**Response Body:**

```json
{
  "id": "e9f33240-e175-4368-a008-78aafb2d4199",
  "reference_id": "dep-001",
  "wallet_id": "6e6d88c0-4930-4ddd-8bcb-e8aa8ec89e71",
  "type": "deposit",
  "amount": 100000,
  "balance_after": 100000,
  "created_at": "2026-06-13T15:04:13.7638126+07:00"
}
```

**Status Code:** `201 Created`

---

### 5. Withdraw

Withdraw funds from the wallet.

**Endpoint:** `POST http://localhost:8080/wallet/withdraw`

**Headers:**

```
Content-Type: application/json
Authorization: Bearer {token}
```

**Request Body:**

```json
{
  "reference_id": "wd-003",
  "amount": 2000
}
```

**Response Body:**

```json
{
  "id": "8501a3e7-91fd-4950-89df-a4b7673d1b1c",
  "reference_id": "wd-003",
  "wallet_id": "6e6d88c0-4930-4ddd-8bcb-e8aa8ec89e71",
  "type": "withdraw",
  "amount": 2000,
  "balance_after": 69000,
  "created_at": "2026-06-13T15:10:48.2599599+07:00"
}
```

**Status Code:** `201 Created`

---

### 6. Transaction History

Retrieve all transactions for the authenticated user's wallet.

**Endpoint:** `GET http://localhost:8080/wallet/history`

**Headers:**

```
Authorization: Bearer {token}
```

**Response Body:**

```json
[
  {
    "id": "ef951753-1f4b-44bc-9f83-4f258f1f95e3",
    "reference_id": "wd-002",
    "wallet_id": "6e6d88c0-4930-4ddd-8bcb-e8aa8ec89e71",
    "type": "withdraw",
    "amount": 1000,
    "balance_after": 71000,
    "created_at": "2026-06-13T15:06:08.132468+07:00"
  },
  {
    "id": "8db0f9f5-fb3f-4d9c-9797-cf6756e21545",
    "reference_id": "wd-001",
    "wallet_id": "6e6d88c0-4930-4ddd-8bcb-e8aa8ec89e71",
    "type": "withdraw",
    "amount": 28000,
    "balance_after": 72000,
    "created_at": "2026-06-13T15:05:19.604421+07:00"
  },
  {
    "id": "e9f33240-e175-4368-a008-78aafb2d4199",
    "reference_id": "dep-001",
    "wallet_id": "6e6d88c0-4930-4ddd-8bcb-e8aa8ec89e71",
    "type": "deposit",
    "amount": 100000,
    "balance_after": 100000,
    "created_at": "2026-06-13T15:04:13.763812+07:00"
  }
]
```

**Status Code:** `200 OK`

---
