package repository

import (
	"context"

	"Payment-Sandbox-App/internal/domain"
)

func (s *Store) CreateUser(ctx context.Context, name, email, passwordHash, role string) (domain.User, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO users (email, name, password_hash, role, wallet_balance, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 0, NOW(), NOW())
		RETURNING id`,
		email, name, passwordHash, role,
	).Scan(&id)
	if err != nil {
		return domain.User{}, err
	}
	return s.GetUserByID(ctx, id)
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, email, name, password_hash, role, wallet_balance, created_at, updated_at
		FROM users WHERE email = $1`, email)
	return scanUser(row)
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (domain.User, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, email, name, password_hash, role, wallet_balance, created_at, updated_at
		FROM users WHERE id = $1`, id)
	return scanUser(row)
}
