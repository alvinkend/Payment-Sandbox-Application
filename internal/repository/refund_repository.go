package repository

import (
	"Payment-Sandbox-App/internal/domain"
	"context"
)

func (s *Store) CreateRefund(ctx context.Context, refund domain.Refund) (domain.Refund, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO refunds (invoice_id, merchant_id, amount, reason, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id`,
		refund.InvoiceID, refund.MerchantID, refund.Amount, refund.Reason, refund.Status,
	).Scan(&id)
	if err != nil {
		return domain.Refund{}, err
	}
	return s.GetRefundByID(ctx, id)
}

func (s *Store) GetRefundByID(ctx context.Context, id int64) (domain.Refund, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, invoice_id, merchant_id, amount, reason, status, approved_at, processed_at, failure_reason, created_at, updated_at
		FROM refunds WHERE id = $1`, id)
	return scanRefund(row)
}

func (s *Store) ListRefunds(ctx context.Context, merchantID *int64, page, limit int) ([]domain.Refund, int, error) {
	query := `SELECT id, invoice_id, merchant_id, amount, reason, status, approved_at, processed_at, failure_reason, created_at, updated_at FROM refunds`
	countQuery := `SELECT COUNT(*) FROM refunds`
	var args []any
	if merchantID != nil {
		query += ` WHERE merchant_id = $1`
		countQuery += ` WHERE merchant_id = $1`
		args = append(args, *merchantID)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if merchantID == nil {
		args = append(args, limit, offset(page, limit))
		query += ` ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	} else {
		args = append(args, limit, offset(page, limit))
		query += ` ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var refunds []domain.Refund
	for rows.Next() {
		refund, err := scanRefund(rows)
		if err != nil {
			return nil, 0, err
		}
		refunds = append(refunds, refund)
	}
	return refunds, total, rows.Err()
}

func (s *Store) GetReservedRefundAmountByInvoice(ctx context.Context, invoiceID int64) (int64, error) {
	var total int64
	err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM refunds
		WHERE invoice_id = $1 AND status IN ($2, $3, $4)`,
		invoiceID,
		domain.RefundRequested,
		domain.RefundApproved,
		domain.RefundSuccess,
	).Scan(&total)
	return total, err
}
