# Payment Sandbox App Backend

Backend simulasi pembayaran berbasis Go untuk:
- registrasi merchant dan login JWT
- refresh token rotation
- invoice management
- payment simulation
- wallet top-up simulation
- refund workflow
- admin dashboard
- unit test untuk service layer inti

## Stack

- Go
- `net/http`
- PostgreSQL via `github.com/jackc/pgx/v5`
- MongoDB (opsional) untuk event audit penting
- JWT via `github.com/golang-jwt/jwt/v5`
- Password hashing via `golang.org/x/crypto/bcrypt`
- Structured logging via logger JSON internal

## Architecture

Layer utama dipisah jelas:
- `internal/httpapi`: handler HTTP, parsing request, response JSON
- `internal/service`: use case / business logic dan state transition
- `internal/store`: akses database / repository layer
- `internal/database`: bootstrap koneksi dan migrasi schema

Beberapa keputusan non-functional yang sudah diterapkan:
- response error 500 disanitasi menjadi `internal server error`
- password hash tidak pernah dikembalikan di response JSON
- refresh token disimpan dalam bentuk hash dan di-rotate saat refresh
- query list memakai pagination
- index database ditambahkan untuk query utama invoice, payment intent, refund, dan top-up

## Run

1. Pastikan PostgreSQL berjalan dan database sudah dibuat (contoh: `payment_sandbox`).
2. Salin `.env.example` bila perlu, lalu sesuaikan `DATABASE_DSN`.
Jika ingin audit event ke MongoDB, set `MONGO_URI`, `MONGO_DATABASE`, serta collection per domain:
`MONGO_INVOICE_EVENTS_COLLECTION`, `MONGO_TOPUP_EVENTS_COLLECTION`, `MONGO_REFUND_EVENTS_COLLECTION`, `MONGO_PAYMENT_EVENTS_COLLECTION`, `MONGO_INVOICE_STATE_COLLECTION`.
Untuk proteksi public token endpoint, atur `PUBLIC_RATE_LIMIT_RPS` dan `PUBLIC_RATE_LIMIT_BURST` bila perlu.
3. Jalankan:

```bash
go mod tidy
go run .
```

Server default berjalan di `http://localhost:8080`.

## Test

```bash
go test ./...
```

Untuk test berbasis database, set `TEST_DATABASE_DSN` (atau `DATABASE_DSN`) ke instance PostgreSQL test.

## Default Admin

- Email: `admin@sandbox.local`
- Password: `admin12345`

## API docs

Swaggo UI tersedia di `http://localhost:8080/swagger/`.
Spec YAML tetap tersedia di [docs/swagger.yaml](/Users/alvin/Documents/Payment-Sandbox-App/docs/swagger.yaml).
