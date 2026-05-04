package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL,
			wallet_balance BIGINT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS invoices (
			id BIGSERIAL PRIMARY KEY,
			merchant_id BIGINT NOT NULL,
			invoice_number TEXT NOT NULL UNIQUE,
			title TEXT NOT NULL,
			description TEXT NOT NULL,
			amount BIGINT NOT NULL,
			status TEXT NOT NULL,
			due_date TIMESTAMPTZ NOT NULL,
			payment_token TEXT NOT NULL UNIQUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			FOREIGN KEY (merchant_id) REFERENCES users(id)
		);`,
		`CREATE TABLE IF NOT EXISTS payment_intents (
			id BIGSERIAL PRIMARY KEY,
			invoice_id BIGINT NOT NULL,
			method TEXT NOT NULL,
			status TEXT NOT NULL,
			amount BIGINT NOT NULL,
			failure_reason TEXT NULL,
			paid_at TIMESTAMPTZ NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			FOREIGN KEY (invoice_id) REFERENCES invoices(id)
		);`,
		`CREATE TABLE IF NOT EXISTS refunds (
			id BIGSERIAL PRIMARY KEY,
			invoice_id BIGINT NOT NULL,
			merchant_id BIGINT NOT NULL,
			amount BIGINT NOT NULL,
			reason TEXT NOT NULL,
			status TEXT NOT NULL,
			approved_at TIMESTAMPTZ NULL,
			processed_at TIMESTAMPTZ NULL,
			failure_reason TEXT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			FOREIGN KEY (invoice_id) REFERENCES invoices(id),
			FOREIGN KEY (merchant_id) REFERENCES users(id)
		);`,
		`CREATE TABLE IF NOT EXISTS wallet_topups (
			id BIGSERIAL PRIMARY KEY,
			merchant_id BIGINT NOT NULL,
			amount BIGINT NOT NULL,
			status TEXT NOT NULL,
			failure_reason TEXT NULL,
			processed_at TIMESTAMPTZ NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			FOREIGN KEY (merchant_id) REFERENCES users(id)
		);`,
		`CREATE TABLE IF NOT EXISTS wallet_ledger (
			id BIGSERIAL PRIMARY KEY,
			merchant_id BIGINT NOT NULL,
			source_type TEXT NOT NULL,
			source_id BIGINT NOT NULL,
			direction TEXT NOT NULL,
			amount BIGINT NOT NULL,
			balance_before BIGINT NOT NULL,
			balance_after BIGINT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			FOREIGN KEY (merchant_id) REFERENCES users(id),
			UNIQUE (source_type, source_id)
		);`,
		`CREATE TABLE IF NOT EXISTS refresh_tokens (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL,
			token_hash TEXT NOT NULL UNIQUE,
			expires_at TIMESTAMPTZ NOT NULL,
			revoked_at TIMESTAMPTZ NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_invoices_merchant_id ON invoices(merchant_id);`,
		`CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);`,
		`CREATE INDEX IF NOT EXISTS idx_payment_intents_invoice_id ON payment_intents(invoice_id);`,
		`CREATE INDEX IF NOT EXISTS idx_refunds_merchant_id ON refunds(merchant_id);`,
		`CREATE INDEX IF NOT EXISTS idx_wallet_topups_merchant_id ON wallet_topups(merchant_id);`,
		`CREATE INDEX IF NOT EXISTS idx_wallet_ledger_merchant_id ON wallet_ledger(merchant_id);`,
		`CREATE INDEX IF NOT EXISTS idx_wallet_ledger_created_at ON wallet_ledger(created_at);`,
		`CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);`,
	}

	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migrate statement failed: %w", err)
		}
	}

	return nil
}
