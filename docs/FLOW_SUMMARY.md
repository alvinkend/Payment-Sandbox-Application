# Payment Sandbox App - Flow Summary

## 1) Arsitektur Singkat

- Pola layer: `handler -> service -> repository`
- DB utama: PostgreSQL
- Audit event: MongoDB (opsional, aktif jika `MONGO_URI` diisi)
- Auth: JWT access token + refresh token rotation

## 2) Auth & Session

- Access token:
  - Format JWT (`HS256`)
  - TTL default: `24h` (`JWT_TTL`)
- Refresh token:
  - Token acak (opaque), disimpan hash di DB
  - TTL default: `168h` (`REFRESH_TOKEN_TTL`)
  - Di-rotate setiap refresh sukses

### Konfigurasi penting

- `JWT_SECRET`: secret untuk sign/verify JWT
- `JWT_ISSUER`: claim issuer (`iss`)

## 3) Peran User

- `MERCHANT`
  - Request topup
  - Kelola invoice
  - Lihat daftar refund miliknya
- `ADMIN`
  - Proses topup
  - Proses payment intent
  - Review/process refund
  - Create admin user via API
- Customer/payer (public)
  - Tidak login
  - Akses invoice via `payment_token`
  - Buat payment intent dan request refund via endpoint public

## 4) Model Wallet & Saldo

- `users.wallet_balance`:
  - Current balance merchant (nilai saldo saat ini)
- `wallet_topups`:
  - Workflow request topup (`PENDING`, `SUCCESS`, `FAILED`)
- `wallet_ledger`:
  - Jurnal mutasi saldo final
  - Dicatat untuk:
    - `TOPUP` (`IN`)
    - `PAYMENT` (`IN`)
    - `REFUND` (`OUT`)
  - Menyimpan `balance_before` dan `balance_after`

Mutasi saldo + insert ledger dilakukan dalam transaksi DB yang sama.

## 5) Flow Bisnis End-to-End

1. Merchant request topup (`PENDING`)
2. Admin proses topup
   - `SUCCESS` -> wallet merchant bertambah
3. Merchant buat invoice (`PENDING`) -> dapat `payment_token`
4. Customer buat payment intent via endpoint public
5. Admin proses payment intent
   - `SUCCESS` -> payment intent `SUCCESS`, invoice `PAID`, wallet merchant bertambah
6. Customer request refund via endpoint public
7. Admin review refund
   - `APPROVE` atau `REJECT`
8. Jika approved, admin process refund
   - `SUCCESS` -> wallet merchant berkurang
   - `FAILED` -> saldo tidak berubah

## 6) Endpoint Kunci

### Auth

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`

### Merchant

- `GET /api/v1/merchant/wallet`
- `POST /api/v1/merchant/topups`
- `GET /api/v1/merchant/topups`
- `POST /api/v1/merchant/invoices`
- `GET /api/v1/merchant/invoices`
- `GET /api/v1/merchant/invoices/{id}`
- `PUT /api/v1/merchant/invoices/{id}`
- `DELETE /api/v1/merchant/invoices/{id}`
- `GET /api/v1/merchant/refunds`

### Admin

- `POST /api/v1/admin/users`
- `GET /api/v1/admin/topups`
- `PATCH /api/v1/admin/topups/{id}`
- `GET /api/v1/admin/payment-intents`
- `PATCH /api/v1/admin/payment-intents/{id}`
- `GET /api/v1/admin/refunds`
- `PATCH /api/v1/admin/refunds/{id}/review`
- `PATCH /api/v1/admin/refunds/{id}/process`
- `GET /api/v1/admin/dashboard`

### Public (customer/payer)

- `GET /public/pay/{token}`
- `POST /public/pay/{token}/intents`
- `POST /public/pay/{token}/refunds`

## 7) Contoh Curl Lengkap

Set base URL:

```bash
BASE_URL="http://localhost:8080"
```

### 7.1 Register merchant

```bash
curl -s -X POST "$BASE_URL/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "name":"TokoBudi",
    "email":"merchant.budi@gmail.com",
    "password":"merchant123"
  }'
```

### 7.2 Login admin

```bash
curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email":"admin@gmail.com",
    "password":"admin"
  }'
```

### 7.3 (Opsional) Create admin via API

```bash
curl -s -X POST "$BASE_URL/api/v1/admin/users" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Admin 2",
    "email":"admin2@gmail.com",
    "password":"admin"
  }'
```

### 7.4 Login merchant

```bash
curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email":"merchant.budi@gmail.com",
    "password":"merchant123"
  }'
```

### 7.5 Merchant create topup

```bash
curl -s -X POST "$BASE_URL/api/v1/merchant/topups" \
  -H "Authorization: Bearer <MERCHANT_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"amount":500000}'
```

### 7.6 Admin list topups

```bash
curl -s -X GET "$BASE_URL/api/v1/admin/topups?page=1&limit=10" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>"
```

### 7.7 Admin process topup success

```bash
curl -s -X PATCH "$BASE_URL/api/v1/admin/topups/<TOPUP_ID>" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"status":"SUCCESS"}'
```

### 7.8 Merchant create invoice

```bash
curl -s -X POST "$BASE_URL/api/v1/merchant/invoices" \
  -H "Authorization: Bearer <MERCHANT_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "title":"Order #123",
    "description":"Pembelian barang",
    "amount":100000,
    "due_date":"2026-05-01"
  }'
```

### 7.9 Merchant list invoices (ambil `payment_token`)

```bash
curl -s -X GET "$BASE_URL/api/v1/merchant/invoices" \
  -H "Authorization: Bearer <MERCHANT_ACCESS_TOKEN>"
```

### 7.10 Customer view public invoice

```bash
curl -s -X GET "$BASE_URL/public/pay/<PAYMENT_TOKEN>"
```

### 7.11 Customer create payment intent

```bash
curl -s -X POST "$BASE_URL/public/pay/<PAYMENT_TOKEN>/intents" \
  -H "Content-Type: application/json" \
  -d '{"method":"VA_DUMMY"}'
```

### 7.12 Admin list payment intents

```bash
curl -s -X GET "$BASE_URL/api/v1/admin/payment-intents?page=1&limit=10" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>"
```

### 7.13 Admin process payment intent success

```bash
curl -s -X PATCH "$BASE_URL/api/v1/admin/payment-intents/<INTENT_ID>" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"status":"SUCCESS"}'
```

### 7.14 Customer request refund

```bash
curl -s -X POST "$BASE_URL/public/pay/<PAYMENT_TOKEN>/refunds" \
  -H "Content-Type: application/json" \
  -d '{
    "amount":20000,
    "reason":"Barang cacat"
  }'
```

### 7.15 Admin list refunds

```bash
curl -s -X GET "$BASE_URL/api/v1/admin/refunds?page=1&limit=10" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>"
```

### 7.16 Admin review refund approve

```bash
curl -s -X PATCH "$BASE_URL/api/v1/admin/refunds/<REFUND_ID>/review" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"action":"APPROVE"}'
```

### 7.17 Admin process refund success

```bash
curl -s -X PATCH "$BASE_URL/api/v1/admin/refunds/<REFUND_ID>/process" \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"status":"SUCCESS"}'
```

### 7.18 Merchant check wallet

```bash
curl -s -X GET "$BASE_URL/api/v1/merchant/wallet" \
  -H "Authorization: Bearer <MERCHANT_ACCESS_TOKEN>"
```

### 7.19 Refresh token

```bash
curl -s -X POST "$BASE_URL/api/v1/auth/refresh" \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<REFRESH_TOKEN>"}'
```

## 8) Catatan Operasional

- `payment_token` adalah token per-invoice untuk endpoint public.
- Endpoint register hanya membuat `MERCHANT`.
- Create `ADMIN` via endpoint admin:
  - `POST /api/v1/admin/users`
- Logging Mongo tetap berjalan jika `MONGO_URI` diisi.
