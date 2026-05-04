package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"Payment-Sandbox-App/internal/domain"
)

type scanner interface {
	Scan(dest ...any) error
}

func offset(page, limit int) int {
	if page <= 1 {
		return 0
	}
	return (page - 1) * limit
}

func scanUser(row scanner) (domain.User, error) {
	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.Role, &user.WalletBalance, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return user, ErrNotFound
	}
	return user, err
}

func scanInvoice(row scanner) (domain.Invoice, error) {
	var invoice domain.Invoice
	err := row.Scan(&invoice.ID, &invoice.MerchantID, &invoice.InvoiceNumber, &invoice.Title, &invoice.Description, &invoice.Amount, &invoice.Status, &invoice.DueDate, &invoice.PaymentToken, &invoice.CreatedAt, &invoice.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return invoice, ErrNotFound
	}
	invoice.PaymentLink = fmt.Sprintf("/public/pay/%s", invoice.PaymentToken)
	return invoice, err
}

func scanPaymentIntent(row scanner) (domain.PaymentIntent, error) {
	var payment domain.PaymentIntent
	var failureReason sql.NullString
	var paidAt sql.NullTime
	err := row.Scan(&payment.ID, &payment.InvoiceID, &payment.Method, &payment.Status, &payment.Amount, &failureReason, &paidAt, &payment.CreatedAt, &payment.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return payment, ErrNotFound
	}
	if failureReason.Valid {
		payment.FailureReason = &failureReason.String
	}
	if paidAt.Valid {
		payment.PaidAt = &paidAt.Time
	}
	return payment, err
}

func scanRefund(row scanner) (domain.Refund, error) {
	var refund domain.Refund
	var approvedAt, processedAt sql.NullTime
	var failureReason sql.NullString
	err := row.Scan(&refund.ID, &refund.InvoiceID, &refund.MerchantID, &refund.Amount, &refund.Reason, &refund.Status, &approvedAt, &processedAt, &failureReason, &refund.CreatedAt, &refund.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return refund, ErrNotFound
	}
	if approvedAt.Valid {
		refund.ApprovedAt = &approvedAt.Time
	}
	if processedAt.Valid {
		refund.ProcessedAt = &processedAt.Time
	}
	if failureReason.Valid {
		refund.FailureReason = &failureReason.String
	}
	return refund, err
}

func scanTopUp(row scanner) (domain.WalletTopUp, error) {
	var topup domain.WalletTopUp
	var processedAt sql.NullTime
	var failureReason sql.NullString
	err := row.Scan(&topup.ID, &topup.MerchantID, &topup.Amount, &topup.Status, &failureReason, &processedAt, &topup.CreatedAt, &topup.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return topup, ErrNotFound
	}
	if processedAt.Valid {
		topup.ProcessedAt = &processedAt.Time
	}
	if failureReason.Valid {
		topup.FailureReason = &failureReason.String
	}
	return topup, err
}

func scanWalletLedger(row scanner) (domain.WalletLedgerEntry, error) {
	var entry domain.WalletLedgerEntry
	err := row.Scan(
		&entry.ID,
		&entry.MerchantID,
		&entry.SourceType,
		&entry.SourceID,
		&entry.Direction,
		&entry.Amount,
		&entry.BalanceBefore,
		&entry.BalanceAfter,
		&entry.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entry, ErrNotFound
	}
	return entry, err
}

func scanRefreshToken(row scanner) (domain.RefreshToken, error) {
	var token domain.RefreshToken
	var revokedAt sql.NullTime
	err := row.Scan(&token.ID, &token.UserID, &token.TokenHash, &token.ExpiresAt, &revokedAt, &token.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return token, ErrNotFound
	}
	if revokedAt.Valid {
		token.RevokedAt = &revokedAt.Time
	}
	return token, err
}
