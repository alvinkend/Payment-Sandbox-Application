package repository

import (
	"Payment-Sandbox-App/internal/domain"
	"context"
)

func (s *Store) CreatePaymentIntent(ctx context.Context, payment domain.PaymentIntent) (domain.PaymentIntent, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO payment_intents (invoice_id, method, status, amount, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id`,
		payment.InvoiceID, payment.Method, payment.Status, payment.Amount,
	).Scan(&id)
	if err != nil {
		return domain.PaymentIntent{}, err
	}
	return s.GetPaymentIntentByID(ctx, id)
}

func (s *Store) GetPaymentIntentByID(ctx context.Context, id int64) (domain.PaymentIntent, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, invoice_id, method, status, amount, failure_reason, paid_at, created_at, updated_at
		FROM payment_intents WHERE id = $1`, id)
	return scanPaymentIntent(row)
}

func (s *Store) ListPaymentIntents(ctx context.Context, page, limit int) ([]domain.PaymentIntent, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM payment_intents`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, invoice_id, method, status, amount, failure_reason, paid_at, created_at, updated_at
		FROM payment_intents ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset(page, limit))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var intents []domain.PaymentIntent
	for rows.Next() {
		intent, err := scanPaymentIntent(rows)
		if err != nil {
			return nil, 0, err
		}
		intents = append(intents, intent)
	}
	return intents, total, rows.Err()
}
