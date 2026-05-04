package repository

import (
	"context"
	"time"

	"Payment-Sandbox-App/internal/domain"
)

func (s *Store) ExpireInvoiceByID(ctx context.Context, invoiceID int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE invoices
		SET status = $1, updated_at = $2
		WHERE id = $3 AND status = $4`,
		domain.InvoiceExpired, now, invoiceID, domain.InvoicePending,
	)
	return err
}

func (s *Store) ExpireOverdueInvoices(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE invoices
		SET status = $1, updated_at = $2
		WHERE status = $3 AND due_date < $4`,
		domain.InvoiceExpired, now, domain.InvoicePending, now,
	)
	return err
}
