package repository

import (
	"context"

	"Payment-Sandbox-App/internal/domain"
)

func (s *Store) CreateTopUp(ctx context.Context, topup domain.WalletTopUp) (domain.WalletTopUp, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO wallet_topups (merchant_id, amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id`,
		topup.MerchantID, topup.Amount, topup.Status,
	).Scan(&id)
	if err != nil {
		return domain.WalletTopUp{}, err
	}
	return s.GetTopUpByID(ctx, id)
}

func (s *Store) GetTopUpByID(ctx context.Context, id int64) (domain.WalletTopUp, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, merchant_id, amount, status, failure_reason, processed_at, created_at, updated_at
		FROM wallet_topups WHERE id = $1`, id)
	return scanTopUp(row)
}

func (s *Store) ListTopUps(ctx context.Context, merchantID *int64, page, limit int) ([]domain.WalletTopUp, int, error) {
	query := `SELECT id, merchant_id, amount, status, failure_reason, processed_at, created_at, updated_at FROM wallet_topups`
	countQuery := `SELECT COUNT(*) FROM wallet_topups`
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

	var topups []domain.WalletTopUp
	for rows.Next() {
		topup, err := scanTopUp(rows)
		if err != nil {
			return nil, 0, err
		}
		topups = append(topups, topup)
	}
	return topups, total, rows.Err()
}
