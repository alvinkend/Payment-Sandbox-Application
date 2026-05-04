package repository

import (
	"context"
	"fmt"
	"strings"

	"Payment-Sandbox-App/internal/domain"
)

func (s *Store) CreateInvoice(ctx context.Context, invoice domain.Invoice) (domain.Invoice, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO invoices (merchant_id, invoice_number, title, description, amount, status, due_date, payment_token, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING id`,
		invoice.MerchantID, invoice.InvoiceNumber, invoice.Title, invoice.Description, invoice.Amount,
		invoice.Status, invoice.DueDate, invoice.PaymentToken,
	).Scan(&id)
	if err != nil {
		return domain.Invoice{}, err
	}
	return s.GetInvoiceByID(ctx, id)
}

func (s *Store) UpdateInvoice(ctx context.Context, invoice domain.Invoice) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE invoices
		SET title = $1, description = $2, amount = $3, due_date = $4, updated_at = NOW()
		WHERE id = $5`,
		invoice.Title, invoice.Description, invoice.Amount, invoice.DueDate, invoice.ID,
	)
	return err
}

func (s *Store) DeleteInvoice(ctx context.Context, id, merchantID int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM invoices WHERE id = $1 AND merchant_id = $2`, id, merchantID)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) GetInvoiceByID(ctx context.Context, id int64) (domain.Invoice, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, merchant_id, invoice_number, title, description, amount, status, due_date, payment_token, created_at, updated_at
		FROM invoices WHERE id = $1`, id)
	return scanInvoice(row)
}

func (s *Store) GetInvoiceByToken(ctx context.Context, token string) (domain.Invoice, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, merchant_id, invoice_number, title, description, amount, status, due_date, payment_token, created_at, updated_at
		FROM invoices WHERE payment_token = $1`, token)
	return scanInvoice(row)
}

func (s *Store) ListInvoices(ctx context.Context, merchantID int64, status string, page, limit int) ([]domain.Invoice, int, error) {
	where := []string{"merchant_id = $1"}
	args := []any{merchantID}
	nextParam := 2
	if status != "" {
		where = append(where, fmt.Sprintf("status = $%d", nextParam))
		args = append(args, status)
		nextParam++
	}

	countQuery := "SELECT COUNT(*) FROM invoices WHERE " + strings.Join(where, " AND ")
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset(page, limit))
	query := fmt.Sprintf(`
		SELECT id, merchant_id, invoice_number, title, description, amount, status, due_date, payment_token, created_at, updated_at
		FROM invoices
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, nextParam, nextParam+1)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var invoices []domain.Invoice
	for rows.Next() {
		invoice, err := scanInvoice(rows)
		if err != nil {
			return nil, 0, err
		}
		invoices = append(invoices, invoice)
	}
	return invoices, total, rows.Err()
}
