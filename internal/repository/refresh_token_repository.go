package repository

import (
	"context"
	"database/sql"
	"time"

	"Payment-Sandbox-App/internal/domain"
)

func (s *Store) CreateRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) (domain.RefreshToken, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id`, userID, tokenHash, expiresAt).Scan(&id)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	return s.GetRefreshTokenByID(ctx, id)
}

func (s *Store) GetRefreshTokenByID(ctx context.Context, id int64) (domain.RefreshToken, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		FROM refresh_tokens WHERE id = $1`, id)
	return scanRefreshToken(row)
}

func (s *Store) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		FROM refresh_tokens WHERE token_hash = $1`, tokenHash)
	return scanRefreshToken(row)
}

func (s *Store) RevokeRefreshToken(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE refresh_tokens SET revoked_at = $1 WHERE id = $2 AND revoked_at IS NULL`,
		time.Now().UTC(), id,
	)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) RotateRefreshToken(ctx context.Context, currentHash, newHash string, newExpiresAt time.Time) (domain.RefreshToken, error) {
	var created domain.RefreshToken
	err := s.ExecTx(ctx, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `
			SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
			FROM refresh_tokens WHERE token_hash = $1`, currentHash)
		current, err := scanRefreshToken(row)
		if err != nil {
			return err
		}
		if current.RevokedAt != nil || current.ExpiresAt.Before(time.Now().UTC()) {
			return ErrNotFound
		}

		now := time.Now().UTC()
		if _, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at = $1 WHERE id = $2`, now, current.ID); err != nil {
			return err
		}

		var id int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO refresh_tokens (user_id, token_hash, expires_at, created_at)
			VALUES ($1, $2, $3, $4)
			RETURNING id`, current.UserID, newHash, newExpiresAt, now).Scan(&id); err != nil {
			return err
		}
		row = tx.QueryRowContext(ctx, `
			SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
			FROM refresh_tokens WHERE id = $1`, id)
		created, err = scanRefreshToken(row)
		return err
	})
	return created, err
}
