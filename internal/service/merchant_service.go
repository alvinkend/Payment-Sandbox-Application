package service

import (
	"context"
	"time"

	"Payment-Sandbox-App/internal/apperr"
	"Payment-Sandbox-App/internal/domain"
	"Payment-Sandbox-App/internal/logx"
	"Payment-Sandbox-App/internal/repository"
)

type merchantService struct {
	repo        repository.MerchantRepository
	logger      *logx.Logger
	eventLogger EventLogger
}

func NewMerchantService(repo repository.MerchantRepository, logger *logx.Logger, eventLogger EventLogger) MerchantService {
	if eventLogger == nil {
		eventLogger = NewNoopEventLogger()
	}
	return &merchantService{repo: repo, logger: logger, eventLogger: eventLogger}
}

func (s *merchantService) GetWallet(ctx context.Context, merchantID int64) (domain.User, error) {
	return s.repo.GetUserByID(ctx, merchantID)
}

func (s *merchantService) ListWalletLedger(ctx context.Context, merchantID int64, page, limit int) ([]domain.WalletLedgerEntry, int, error) {
	return s.repo.ListWalletLedger(ctx, merchantID, page, limit)
}

func (s *merchantService) CreateTopUp(ctx context.Context, merchantID int64, amount int64) (domain.WalletTopUp, error) {
	if amount <= 0 {
		return domain.WalletTopUp{}, apperr.BadRequest("amount must be greater than 0")
	}
	topup, err := s.repo.CreateTopUp(ctx, domain.WalletTopUp{MerchantID: merchantID, Amount: amount, Status: domain.TopUpPending})
	if err == nil {
		s.logger.Info("wallet topup requested", logx.Field("merchant_id", merchantID), logx.Field("topup_id", topup.ID), logx.Field("amount", amount))
		if auditErr := s.eventLogger.LogTopUpEvent(ctx, "create_topup", map[string]any{
			"topup_id":    topup.ID,
			"merchant_id": topup.MerchantID,
			"amount":      topup.Amount,
			"status":      topup.Status,
		}); auditErr != nil {
			s.logger.Error("failed to write audit event", logx.Field("event_type", "create_topup"), logx.Field("error", auditErr.Error()))
		}
	}
	return topup, err
}

func (s *merchantService) ListTopUps(ctx context.Context, merchantID int64, page, limit int) ([]domain.WalletTopUp, int, error) {
	return s.repo.ListTopUps(ctx, &merchantID, page, limit)
}

func (s *merchantService) CreateInvoice(ctx context.Context, merchantID int64, title, description string, amount int64, dueDate time.Time) (domain.Invoice, error) {
	if amount <= 0 {
		return domain.Invoice{}, apperr.BadRequest("amount must be greater than 0")
	}
	if dueDate.Before(time.Now().Truncate(24 * time.Hour)) {
		return domain.Invoice{}, apperr.BadRequest("due_date must be today or later")
	}
	number, err := randomToken("INV", 6)
	if err != nil {
		return domain.Invoice{}, err
	}
	token, err := randomToken("pay", 16)
	if err != nil {
		return domain.Invoice{}, err
	}
	invoice, err := s.repo.CreateInvoice(ctx, domain.Invoice{
		MerchantID:    merchantID,
		InvoiceNumber: number,
		Title:         title,
		Description:   description,
		Amount:        amount,
		Status:        domain.InvoicePending,
		DueDate:       dueDate,
		PaymentToken:  token,
	})
	if err == nil {
		s.logger.Info("invoice created", logx.Field("merchant_id", merchantID), logx.Field("invoice_id", invoice.ID), logx.Field("invoice_number", invoice.InvoiceNumber))
		if auditErr := s.eventLogger.LogInvoiceEvent(ctx, "create_invoice", map[string]any{
			"merchant_id":    merchantID,
			"invoice_id":     invoice.ID,
			"invoice_number": invoice.InvoiceNumber,
			"amount":         invoice.Amount,
			"status":         invoice.Status,
			"due_date":       invoice.DueDate,
		}); auditErr != nil {
			s.logger.Error("failed to write audit event", logx.Field("event_type", "create_invoice"), logx.Field("error", auditErr.Error()))
		}
		if auditErr := s.eventLogger.UpsertInvoiceState(ctx, invoice, "create_invoice"); auditErr != nil {
			s.logger.Error("failed to upsert invoice state", logx.Field("event_type", "create_invoice"), logx.Field("error", auditErr.Error()))
		}
	}
	return invoice, err
}

func (s *merchantService) ListInvoices(ctx context.Context, merchantID int64, status string, page, limit int) ([]domain.Invoice, int, error) {
	return s.repo.ListInvoices(ctx, merchantID, status, page, limit)
}

func (s *merchantService) GetInvoice(ctx context.Context, merchantID, invoiceID int64) (domain.Invoice, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return domain.Invoice{}, err
	}
	if invoice.MerchantID != merchantID {
		return domain.Invoice{}, apperr.Forbidden("forbidden")
	}
	return invoice, nil
}

func (s *merchantService) UpdateInvoice(ctx context.Context, merchantID, invoiceID int64, title, description string, amount int64, dueDate time.Time) (domain.Invoice, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return domain.Invoice{}, err
	}
	if invoice.MerchantID != merchantID {
		return domain.Invoice{}, apperr.Forbidden("forbidden")
	}
	if invoice.Status != domain.InvoicePending {
		return domain.Invoice{}, apperr.BadRequest("only pending invoice can be updated")
	}
	invoice.Title = title
	invoice.Description = description
	invoice.Amount = amount
	invoice.DueDate = dueDate
	if err := s.repo.UpdateInvoice(ctx, invoice); err != nil {
		return domain.Invoice{}, err
	}
	updatedInvoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return domain.Invoice{}, err
	}
	if auditErr := s.eventLogger.LogInvoiceEvent(ctx, "update_invoice", map[string]any{
		"merchant_id":    merchantID,
		"invoice_id":     updatedInvoice.ID,
		"invoice_number": updatedInvoice.InvoiceNumber,
		"amount":         updatedInvoice.Amount,
		"status":         updatedInvoice.Status,
		"due_date":       updatedInvoice.DueDate,
	}); auditErr != nil {
		s.logger.Error("failed to write audit event", logx.Field("event_type", "update_invoice"), logx.Field("error", auditErr.Error()))
	}
	if auditErr := s.eventLogger.UpsertInvoiceState(ctx, updatedInvoice, "update_invoice"); auditErr != nil {
		s.logger.Error("failed to upsert invoice state", logx.Field("event_type", "update_invoice"), logx.Field("error", auditErr.Error()))
	}
	return updatedInvoice, nil
}

func (s *merchantService) DeleteInvoice(ctx context.Context, merchantID, invoiceID int64) error {
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return err
	}
	if invoice.MerchantID != merchantID {
		return apperr.Forbidden("forbidden")
	}
	if err := s.repo.DeleteInvoice(ctx, invoiceID, merchantID); err != nil {
		return err
	}
	if auditErr := s.eventLogger.LogInvoiceEvent(ctx, "delete_invoice", map[string]any{
		"merchant_id":    merchantID,
		"invoice_id":     invoice.ID,
		"invoice_number": invoice.InvoiceNumber,
		"amount":         invoice.Amount,
		"status":         invoice.Status,
	}); auditErr != nil {
		s.logger.Error("failed to write audit event", logx.Field("event_type", "delete_invoice"), logx.Field("error", auditErr.Error()))
	}
	return nil
}

func (s *merchantService) ListRefunds(ctx context.Context, merchantID int64, page, limit int) ([]domain.Refund, int, error) {
	return s.repo.ListRefunds(ctx, &merchantID, page, limit)
}
