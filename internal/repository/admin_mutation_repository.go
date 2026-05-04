package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"Payment-Sandbox-App/internal/domain"
)

const (
	ledgerSourceTopUp   = "TOPUP"
	ledgerSourcePayment = "PAYMENT"
	ledgerSourceRefund  = "REFUND"
	ledgerDirectionIn   = "IN"
	ledgerDirectionOut  = "OUT"
)

func (s *Store) ProcessTopUpStatus(ctx context.Context, topupID int64, status string, now time.Time) error {
	return s.ExecTx(ctx, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `
			SELECT id, merchant_id, amount, status, failure_reason, processed_at, created_at, updated_at
			FROM wallet_topups
			WHERE id = $1
			FOR UPDATE`, topupID)
		topup, err := scanTopUp(row)
		if err != nil {
			return err
		}
		if topup.Status != domain.TopUpPending {
			return errors.New("topup already processed")
		}

		result, err := tx.ExecContext(ctx, `
			UPDATE wallet_topups
			SET status = $1, processed_at = $2, updated_at = $3
			WHERE id = $4 AND status = $5`, status, now, now, topupID, domain.TopUpPending)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return errors.New("topup already processed")
		}
		if status == domain.TopUpSuccess {
			var balanceBefore int64
			if err := tx.QueryRowContext(ctx, `SELECT wallet_balance FROM users WHERE id = $1 FOR UPDATE`, topup.MerchantID).Scan(&balanceBefore); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrNotFound
				}
				return err
			}
			balanceAfter := balanceBefore + topup.Amount
			if _, err := tx.ExecContext(ctx, `
				UPDATE users
				SET wallet_balance = $1, updated_at = $2
				WHERE id = $3`, balanceAfter, now, topup.MerchantID); err != nil {
				return err
			}
			if err := insertWalletLedgerEntry(ctx, tx, topup.MerchantID, ledgerSourceTopUp, topup.ID, ledgerDirectionIn, topup.Amount, balanceBefore, balanceAfter, now); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) ProcessPaymentIntentStatus(ctx context.Context, intentID int64, status string, now time.Time) error {
	return s.ExecTx(ctx, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `
			SELECT id, invoice_id, method, status, amount, failure_reason, paid_at, created_at, updated_at
			FROM payment_intents
			WHERE id = $1
			FOR UPDATE`, intentID)
		intent, err := scanPaymentIntent(row)
		if err != nil {
			return err
		}
		if intent.Status != domain.PaymentPending {
			return errors.New("payment intent already processed")
		}

		var invoiceMerchantID int64
		var invoiceStatus string
		var dueDate time.Time
		if err := tx.QueryRowContext(ctx, `SELECT merchant_id, status, due_date FROM invoices WHERE id = $1 FOR UPDATE`, intent.InvoiceID).Scan(&invoiceMerchantID, &invoiceStatus, &dueDate); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if invoiceStatus != domain.InvoicePending {
			return errors.New("invoice is not pending")
		}
		if dueDate.Before(time.Now()) {
			if _, err := tx.ExecContext(ctx, `
				UPDATE invoices
				SET status = $1, updated_at = $2
				WHERE id = $3`, domain.InvoiceExpired, now, intent.InvoiceID); err != nil {
				return err
			}
			return errors.New("invoice expired")
		}

		if status == domain.PaymentSuccess {
			result, err := tx.ExecContext(ctx, `
				UPDATE payment_intents
				SET status = $1, paid_at = $2, updated_at = $3
				WHERE id = $4 AND status = $5`, status, now, now, intentID, domain.PaymentPending)
			if err != nil {
				return err
			}
			affected, _ := result.RowsAffected()
			if affected == 0 {
				return errors.New("payment intent already processed")
			}
			result, err = tx.ExecContext(ctx, `
				UPDATE invoices
				SET status = $1, updated_at = $2
				WHERE id = $3 AND status = $4`, domain.InvoicePaid, now, intent.InvoiceID, domain.InvoicePending)
			if err != nil {
				return err
			}
			affected, _ = result.RowsAffected()
			if affected == 0 {
				return errors.New("invoice is not pending")
			}
			var balanceBefore int64
			if err := tx.QueryRowContext(ctx, `SELECT wallet_balance FROM users WHERE id = $1 FOR UPDATE`, invoiceMerchantID).Scan(&balanceBefore); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrNotFound
				}
				return err
			}
			balanceAfter := balanceBefore + intent.Amount
			if _, err := tx.ExecContext(ctx, `
				UPDATE users
				SET wallet_balance = $1, updated_at = $2
				WHERE id = $3`, balanceAfter, now, invoiceMerchantID); err != nil {
				return err
			}
			if err := insertWalletLedgerEntry(ctx, tx, invoiceMerchantID, ledgerSourcePayment, intent.ID, ledgerDirectionIn, intent.Amount, balanceBefore, balanceAfter, now); err != nil {
				return err
			}
			return nil
		}

		result, err := tx.ExecContext(ctx, `
			UPDATE payment_intents
			SET status = $1, updated_at = $2
			WHERE id = $3 AND status = $4`, status, now, intentID, domain.PaymentPending)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return errors.New("payment intent already processed")
		}
		return nil
	})
}

func (s *Store) ReviewRefundStatus(ctx context.Context, refundID int64, status string, now time.Time) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE refunds
		SET status = $1, approved_at = $2, updated_at = $3
		WHERE id = $4 AND status = $5`, status, now, now, refundID, domain.RefundRequested)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return errors.New("refund must be in requested status")
	}
	return nil
}

func (s *Store) ProcessRefundStatus(ctx context.Context, refundID int64, status string, now time.Time) error {
	return s.ExecTx(ctx, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `
			SELECT id, invoice_id, merchant_id, amount, reason, status, approved_at, processed_at, failure_reason, created_at, updated_at
			FROM refunds
			WHERE id = $1
			FOR UPDATE`, refundID)
		refund, err := scanRefund(row)
		if err != nil {
			return err
		}
		if refund.Status != domain.RefundApproved {
			return errors.New("refund must be approved before processing")
		}

		if status == domain.RefundSuccess {
			var invoiceAmount int64
			if err := tx.QueryRowContext(ctx, `SELECT amount FROM invoices WHERE id = $1 FOR UPDATE`, refund.InvoiceID).Scan(&invoiceAmount); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrNotFound
				}
				return err
			}
			var totalSuccessfulRefund int64
			if err := tx.QueryRowContext(ctx, `
				SELECT COALESCE(SUM(amount), 0)
				FROM refunds
				WHERE invoice_id = $1 AND status = $2 AND id <> $3`,
				refund.InvoiceID, domain.RefundSuccess, refund.ID,
			).Scan(&totalSuccessfulRefund); err != nil {
				return err
			}
			if totalSuccessfulRefund+refund.Amount > invoiceAmount {
				return errors.New("refund amount exceeds invoice amount")
			}

			var balance int64
			if err := tx.QueryRowContext(ctx, `SELECT wallet_balance FROM users WHERE id = $1 FOR UPDATE`, refund.MerchantID).Scan(&balance); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrNotFound
				}
				return err
			}
			if balance < refund.Amount {
				return errors.New("merchant wallet balance is insufficient")
			}
			balanceAfter := balance - refund.Amount
			if _, err := tx.ExecContext(ctx, `
				UPDATE users
				SET wallet_balance = $1, updated_at = $2
				WHERE id = $3`, balanceAfter, now, refund.MerchantID); err != nil {
				return err
			}
			if err := insertWalletLedgerEntry(ctx, tx, refund.MerchantID, ledgerSourceRefund, refund.ID, ledgerDirectionOut, refund.Amount, balance, balanceAfter, now); err != nil {
				return err
			}
		}

		result, err := tx.ExecContext(ctx, `
			UPDATE refunds
			SET status = $1, processed_at = $2, updated_at = $3
			WHERE id = $4 AND status = $5`, status, now, now, refundID, domain.RefundApproved)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return errors.New("refund must be approved before processing")
		}
		return nil
	})
}

func insertWalletLedgerEntry(ctx context.Context, tx *sql.Tx, merchantID int64, sourceType string, sourceID int64, direction string, amount int64, balanceBefore int64, balanceAfter int64, now time.Time) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO wallet_ledger (
			merchant_id, source_type, source_id, direction, amount, balance_before, balance_after, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		merchantID, sourceType, sourceID, direction, amount, balanceBefore, balanceAfter, now,
	)
	return err
}
