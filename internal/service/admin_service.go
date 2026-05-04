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

type adminService struct {
	repo        repository.AdminRepository
	logger      *logx.Logger
	eventLogger EventLogger
}

func NewAdminService(repo repository.AdminRepository, logger *logx.Logger, eventLogger EventLogger) AdminService {
	if eventLogger == nil {
		eventLogger = NewNoopEventLogger()
	}
	return &adminService{repo: repo, logger: logger, eventLogger: eventLogger}
}

func (s *adminService) CreateAdminUser(ctx context.Context, name, email, password string) (domain.User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	if name == "" || email == "" || password == "" {
		return domain.User{}, apperr.BadRequest("name, email, and password are required")
	}
	if _, err := s.repo.GetUserByEmail(ctx, email); err == nil {
		return domain.User{}, apperr.BadRequest("email already registered")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return domain.User{}, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.repo.CreateUser(ctx, name, email, hash, domain.RoleAdmin)
	if err != nil {
		return domain.User{}, err
	}
	s.logger.Info("admin created by admin api", logx.Field("user_id", user.ID), logx.Field("email", user.Email))
	return user, nil
}

func (s *adminService) ListTopUps(ctx context.Context, page, limit int) ([]domain.WalletTopUp, int, error) {
	return s.repo.ListTopUps(ctx, nil, page, limit)
}

func (s *adminService) UpdateTopUpStatus(ctx context.Context, topupID int64, status string) (domain.WalletTopUp, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != domain.TopUpSuccess && status != domain.TopUpFailed {
		return domain.WalletTopUp{}, apperr.BadRequest("invalid topup status")
	}
	if err := s.repo.ProcessTopUpStatus(ctx, topupID, status, time.Now().UTC()); err != nil {
		return domain.WalletTopUp{}, err
	}
	topup, err := s.repo.GetTopUpByID(ctx, topupID)
	if err != nil {
		return domain.WalletTopUp{}, err
	}
	if auditErr := s.eventLogger.LogTopUpEvent(ctx, "update_topup_status", map[string]any{
		"topup_id":    topup.ID,
		"merchant_id": topup.MerchantID,
		"amount":      topup.Amount,
		"status":      topup.Status,
	}); auditErr != nil {
		s.logger.Error("failed to write audit event", logx.Field("event_type", "update_topup_status"), logx.Field("error", auditErr.Error()))
	}
	return topup, nil
}

func (s *adminService) ListPaymentIntents(ctx context.Context, page, limit int) ([]domain.PaymentIntent, int, error) {
	return s.repo.ListPaymentIntents(ctx, page, limit)
}

func (s *adminService) UpdatePaymentIntentStatus(ctx context.Context, intentID int64, status string) (domain.PaymentIntent, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != domain.PaymentSuccess && status != domain.PaymentFailed {
		return domain.PaymentIntent{}, apperr.BadRequest("invalid payment status")
	}
	if err := s.repo.ProcessPaymentIntentStatus(ctx, intentID, status, time.Now().UTC()); err != nil {
		return domain.PaymentIntent{}, err
	}
	return s.repo.GetPaymentIntentByID(ctx, intentID)
}

func (s *adminService) ListRefunds(ctx context.Context, page, limit int) ([]domain.Refund, int, error) {
	return s.repo.ListRefunds(ctx, nil, page, limit)
}

func (s *adminService) ReviewRefund(ctx context.Context, refundID int64, approve bool) (domain.Refund, error) {
	status := domain.RefundRejected
	if approve {
		status = domain.RefundApproved
	}
	refund, err := s.repo.GetRefundByID(ctx, refundID)
	if err != nil {
		return domain.Refund{}, err
	}
	if refund.Status != domain.RefundRequested {
		return domain.Refund{}, apperr.BadRequest("refund must be in requested status")
	}
	if err := s.repo.ReviewRefundStatus(ctx, refundID, status, time.Now().UTC()); err != nil {
		return domain.Refund{}, err
	}
	updated, err := s.repo.GetRefundByID(ctx, refundID)
	if err != nil {
		return domain.Refund{}, err
	}
	if auditErr := s.eventLogger.LogRefundEvent(ctx, "review_refund", map[string]any{
		"refund_id":     updated.ID,
		"invoice_id":    updated.InvoiceID,
		"merchant_id":   updated.MerchantID,
		"amount":        updated.Amount,
		"status":        updated.Status,
		"review_action": status,
	}); auditErr != nil {
		s.logger.Error("failed to write audit event", logx.Field("event_type", "review_refund"), logx.Field("error", auditErr.Error()))
	}
	return updated, nil
}

func (s *adminService) ProcessRefund(ctx context.Context, refundID int64, status string) (domain.Refund, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != domain.RefundSuccess && status != domain.RefundFailed {
		return domain.Refund{}, apperr.BadRequest("invalid refund status")
	}
	if err := s.repo.ProcessRefundStatus(ctx, refundID, status, time.Now().UTC()); err != nil {
		return domain.Refund{}, err
	}
	updated, err := s.repo.GetRefundByID(ctx, refundID)
	if err != nil {
		return domain.Refund{}, err
	}
	if auditErr := s.eventLogger.LogRefundEvent(ctx, "process_refund", map[string]any{
		"refund_id":      updated.ID,
		"invoice_id":     updated.InvoiceID,
		"merchant_id":    updated.MerchantID,
		"amount":         updated.Amount,
		"status":         updated.Status,
		"process_status": status,
	}); auditErr != nil {
		s.logger.Error("failed to write audit event", logx.Field("event_type", "process_refund"), logx.Field("error", auditErr.Error()))
	}
	return updated, nil
}

func (s *adminService) Dashboard(ctx context.Context, merchantID *int64, dateFrom, dateTo string) (domain.DashboardStats, error) {
	return s.repo.DashboardStats(ctx, merchantID, dateFrom, dateTo)
}
