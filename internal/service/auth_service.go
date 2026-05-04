package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"Payment-Sandbox-App/internal/apperr"
	"Payment-Sandbox-App/internal/auth"
	"Payment-Sandbox-App/internal/domain"
	"Payment-Sandbox-App/internal/logx"
	"Payment-Sandbox-App/internal/repository"
)

type authService struct {
	repo       repository.AuthRepository
	auth       *auth.Manager
	logger     *logx.Logger
	refreshTTL time.Duration
}

func NewAuthService(repo repository.AuthRepository, authManager *auth.Manager, logger *logx.Logger, refreshTTL time.Duration) AuthService {
	return &authService{repo: repo, auth: authManager, logger: logger, refreshTTL: refreshTTL}
}

func (s *authService) RegisterMerchant(ctx context.Context, name, email, password string) (AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	if name == "" || email == "" || password == "" {
		return AuthResult{}, apperr.BadRequest("name, email, and password are required")
	}
	if _, err := s.repo.GetUserByEmail(ctx, email); err == nil {
		return AuthResult{}, apperr.BadRequest("email already registered")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return AuthResult{}, err
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return AuthResult{}, err
	}
	user, err := s.repo.CreateUser(ctx, name, email, hash, domain.RoleMerchant)
	if err != nil {
		return AuthResult{}, err
	}

	s.logger.Info("merchant registered", logx.Field("user_id", user.ID), logx.Field("email", user.Email))
	return s.issueSession(ctx, user)
}

func (s *authService) Login(ctx context.Context, email, password string) (AuthResult, error) {
	user, err := s.repo.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return AuthResult{}, apperr.Unauthorized("invalid credentials")
	}
	if err := auth.ComparePassword(user.PasswordHash, strings.TrimSpace(password)); err != nil {
		return AuthResult{}, apperr.Unauthorized("invalid credentials")
	}
	return s.issueSession(ctx, user)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (AuthResult, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return AuthResult{}, apperr.BadRequest("refresh_token is required")
	}

	currentHash := refreshTokenHash(refreshToken)
	current, err := s.repo.GetRefreshTokenByHash(ctx, currentHash)
	if err != nil {
		return AuthResult{}, apperr.Unauthorized("invalid refresh token")
	}
	if current.RevokedAt != nil || current.ExpiresAt.Before(time.Now().UTC()) {
		return AuthResult{}, apperr.Unauthorized("invalid refresh token")
	}

	nextToken, err := randomToken("rt", 32)
	if err != nil {
		return AuthResult{}, err
	}
	nextExpiresAt := time.Now().UTC().Add(s.refreshTTL)
	if _, err := s.repo.RotateRefreshToken(ctx, currentHash, refreshTokenHash(nextToken), nextExpiresAt); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return AuthResult{}, apperr.Unauthorized("invalid refresh token")
		}
		return AuthResult{}, err
	}

	user, err := s.repo.GetUserByID(ctx, current.UserID)
	if err != nil {
		return AuthResult{}, err
	}
	return s.issueAccessToken(user, nextToken, nextExpiresAt)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return apperr.BadRequest("refresh_token is required")
	}

	current, err := s.repo.GetRefreshTokenByHash(ctx, refreshTokenHash(refreshToken))
	if err != nil {
		return apperr.Unauthorized("invalid refresh token")
	}
	if current.RevokedAt != nil || current.ExpiresAt.Before(time.Now().UTC()) {
		return apperr.Unauthorized("invalid refresh token")
	}
	if err := s.repo.RevokeRefreshToken(ctx, current.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperr.Unauthorized("invalid refresh token")
		}
		return err
	}
	return nil
}

func (s *authService) GetCurrentUser(ctx context.Context, userID int64) (domain.User, error) {
	return s.repo.GetUserByID(ctx, userID)
}

func (s *authService) SeedAdmin(ctx context.Context, email, password string) error {
	_, err := s.repo.GetUserByEmail(ctx, email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	_, err = s.repo.CreateUser(ctx, "Sandbox Admin", email, hash, domain.RoleAdmin)
	return err
}

func (s *authService) issueSession(ctx context.Context, user domain.User) (AuthResult, error) {
	refreshToken, err := randomToken("rt", 32)
	if err != nil {
		return AuthResult{}, err
	}
	refreshExpiresAt := time.Now().UTC().Add(s.refreshTTL)
	if _, err := s.repo.CreateRefreshToken(ctx, user.ID, refreshTokenHash(refreshToken), refreshExpiresAt); err != nil {
		return AuthResult{}, err
	}
	return s.issueAccessToken(user, refreshToken, refreshExpiresAt)
}

func (s *authService) issueAccessToken(user domain.User, refreshToken string, refreshExpiresAt time.Time) (AuthResult, error) {
	accessToken, accessExpiresAt, err := s.auth.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		User:             user,
		TokenType:        "Bearer",
		AccessToken:      accessToken,
		AccessExpiresAt:  accessExpiresAt,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}
