package repository

import (
	"context"
	"fmt"
	"strings"

	"Payment-Sandbox-App/internal/domain"
)

func (s *Store) DashboardStats(ctx context.Context, merchantID *int64, dateFrom, dateTo string) (domain.DashboardStats, error) {
	invoiceFilter := []string{"1=1"}
	var invoiceArgs []any
	nextParam := 1
	if merchantID != nil {
		invoiceFilter = append(invoiceFilter, fmt.Sprintf("merchant_id = $%d", nextParam))
		invoiceArgs = append(invoiceArgs, *merchantID)
		nextParam++
	}
	if dateFrom != "" {
		invoiceFilter = append(invoiceFilter, fmt.Sprintf("created_at::date >= $%d::date", nextParam))
		invoiceArgs = append(invoiceArgs, dateFrom)
		nextParam++
	}
	if dateTo != "" {
		invoiceFilter = append(invoiceFilter, fmt.Sprintf("created_at::date <= $%d::date", nextParam))
		invoiceArgs = append(invoiceArgs, dateTo)
		nextParam++
	}

	var stats domain.DashboardStats
	invoiceQuery := `SELECT
		COUNT(*) AS total_invoices,
		COALESCE(SUM(CASE WHEN status = 'PAID' THEN 1 ELSE 0 END), 0) AS total_paid,
		0 AS total_failed,
		COALESCE(SUM(CASE WHEN status = 'EXPIRED' THEN 1 ELSE 0 END), 0) AS total_expired,
		COALESCE(SUM(CASE WHEN status = 'PAID' THEN amount ELSE 0 END), 0) AS total_transaction_value
		FROM invoices
		WHERE ` + strings.Join(invoiceFilter, " AND ")
	if err := s.db.QueryRowContext(ctx, invoiceQuery, invoiceArgs...).Scan(
		&stats.TotalInvoices, &stats.TotalPaid, &stats.TotalFailed, &stats.TotalExpired, &stats.TotalTransactionValue,
	); err != nil {
		return stats, err
	}

	paymentFilter := []string{"1=1"}
	var paymentArgs []any
	nextParam = 1
	if merchantID != nil {
		paymentFilter = append(paymentFilter, fmt.Sprintf("i.merchant_id = $%d", nextParam))
		paymentArgs = append(paymentArgs, *merchantID)
		nextParam++
	}
	if dateFrom != "" {
		paymentFilter = append(paymentFilter, fmt.Sprintf("pi.created_at::date >= $%d::date", nextParam))
		paymentArgs = append(paymentArgs, dateFrom)
		nextParam++
	}
	if dateTo != "" {
		paymentFilter = append(paymentFilter, fmt.Sprintf("pi.created_at::date <= $%d::date", nextParam))
		paymentArgs = append(paymentArgs, dateTo)
		nextParam++
	}
	paymentQuery := `SELECT COALESCE(SUM(CASE WHEN pi.status = 'FAILED' THEN 1 ELSE 0 END), 0)
		FROM payment_intents pi
		JOIN invoices i ON i.id = pi.invoice_id
		WHERE ` + strings.Join(paymentFilter, " AND ")
	if err := s.db.QueryRowContext(ctx, paymentQuery, paymentArgs...).Scan(&stats.TotalFailed); err != nil {
		return stats, err
	}

	refundFilter := []string{"status = 'SUCCESS'"}
	var refundArgs []any
	nextParam = 1
	if merchantID != nil {
		refundFilter = append(refundFilter, fmt.Sprintf("merchant_id = $%d", nextParam))
		refundArgs = append(refundArgs, *merchantID)
		nextParam++
	}
	if dateFrom != "" {
		refundFilter = append(refundFilter, fmt.Sprintf("created_at::date >= $%d::date", nextParam))
		refundArgs = append(refundArgs, dateFrom)
		nextParam++
	}
	if dateTo != "" {
		refundFilter = append(refundFilter, fmt.Sprintf("created_at::date <= $%d::date", nextParam))
		refundArgs = append(refundArgs, dateTo)
		nextParam++
	}
	refundQuery := `SELECT COALESCE(SUM(amount), 0) FROM refunds WHERE ` + strings.Join(refundFilter, " AND ")
	if err := s.db.QueryRowContext(ctx, refundQuery, refundArgs...).Scan(&stats.TotalRefundValue); err != nil {
		return stats, err
	}

	return stats, nil
}
