package repository

import (
	"context"

	"Payment-Sandbox-App/internal/domain"
)

func (s *Store) ListWalletLedger(ctx context.Context, merchantID int64, page, limit int) ([]domain.WalletLedgerEntry, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wallet_ledger WHERE merchant_id = $1`, merchantID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, merchant_id, source_type, source_id, direction, amount, balance_before, balance_after, created_at
		FROM wallet_ledger
		WHERE merchant_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`, merchantID, limit, offset(page, limit))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []domain.WalletLedgerEntry
	for rows.Next() {
		entry, err := scanWalletLedger(rows)
		if err != nil {
			return nil, 0, err
		}
		entries = append(entries, entry)
	}
	return entries, total, rows.Err()
}
