package service

import (
	"context"
	"strings"
	"time"

	"Payment-Sandbox-App/internal/apperr"
	"Payment-Sandbox-App/internal/domain"
	"Payment-Sandbox-App/internal/logx"
	"Payment-Sandbox-App/internal/repository"
)

type publicService struct {
	repo        repository.PublicRepository
	logger      *logx.Logger
	eventLogger EventLogger
}

func NewPublicService(repo repository.PublicRepository, logger *logx.Logger, eventLogger EventLogger) PublicService {
	if eventLogger == nil {
		eventLogger = NewNoopEventLogger()
	}
	return &publicService{repo: repo, logger: logger, eventLogger: eventLogger}
}

func (s *publicService) GetPublicInvoice(ctx context.Context, token string) (domain.Invoice, error) {
	invoice, err := s.repo.GetInvoiceByToken(ctx, token)
	if err != nil {
		return domain.Invoice{}, err
	}
	if invoice.Status == domain.InvoicePending && invoice.DueDate.Before(time.Now()) {
		if err := s.ExpireOverdueInvoices(ctx); err != nil {
			return domain.Invoice{}, err
		}
		invoice.Status = domain.InvoiceExpired
	}
	return invoice, nil
}

func (s *publicService) CreatePaymentIntent(ctx context.Context, token, method string) (domain.Invoice, domain.PaymentIntent, error) {
	invoice, err := s.repo.GetInvoiceByToken(ctx, token)
	if err != nil {
		return domain.Invoice{}, domain.PaymentIntent{}, err
	}
	if invoice.Status != domain.InvoicePending {
		return domain.Invoice{}, domain.PaymentIntent{}, apperr.BadRequest("invoice is not payable")
	}
	if invoice.DueDate.Before(time.Now()) {
		if err := s.repo.ExpireInvoiceByID(ctx, invoice.ID, time.Now().UTC()); err != nil {
			return domain.Invoice{}, domain.PaymentIntent{}, err
		}
		return domain.Invoice{}, domain.PaymentIntent{}, apperr.BadRequest("invoice expired")
	}

	method = strings.ToUpper(strings.TrimSpace(method))
	switch method {
	case domain.PaymentMethodWallet, domain.PaymentMethodVADummy, domain.PaymentMethodEWalletDummy:
	default:
		return domain.Invoice{}, domain.PaymentIntent{}, apperr.BadRequest("invalid payment method")
	}

	intent, err := s.repo.CreatePaymentIntent(ctx, domain.PaymentIntent{
		InvoiceID: invoice.ID,
		Method:    method,
		Status:    domain.PaymentPending,
		Amount:    invoice.Amount,
	})
	if err == nil {
		s.logger.Info("payment simulation created", logx.Field("invoice_id", invoice.ID), logx.Field("payment_intent_id", intent.ID), logx.Field("method", intent.Method))
		if auditErr := s.eventLogger.LogPaymentEvent(ctx, "payment_simulation", map[string]any{
			"invoice_id":            invoice.ID,
			"payment_intent_id":     intent.ID,
			"method":                intent.Method,
			"amount":                intent.Amount,
			"payment_intent_status": intent.Status,
		}); auditErr != nil {
			s.logger.Error("failed to write audit event", logx.Field("event_type", "payment_simulation"), logx.Field("error", auditErr.Error()))
		}
	}
	return invoice, intent, err
}

func (s *publicService) RequestRefund(ctx context.Context, token string, amount int64, reason string) (domain.Invoice, domain.Refund, error) {
	if amount <= 0 {
		return domain.Invoice{}, domain.Refund{}, apperr.BadRequest("amount must be greater than 0")
	}
	invoice, err := s.repo.GetInvoiceByToken(ctx, token)
	if err != nil {
		return domain.Invoice{}, domain.Refund{}, err
	}
	if invoice.Status != domain.InvoicePaid {
		return domain.Invoice{}, domain.Refund{}, apperr.BadRequest("refund only allowed for paid invoice")
	}
	reservedAmount, err := s.repo.GetReservedRefundAmountByInvoice(ctx, invoice.ID)
	if err != nil {
		return domain.Invoice{}, domain.Refund{}, err
	}
	if reservedAmount+amount > invoice.Amount {
		return domain.Invoice{}, domain.Refund{}, apperr.BadRequest("refund amount exceeds invoice amount")
	}
	refund, err := s.repo.CreateRefund(ctx, domain.Refund{
		InvoiceID:  invoice.ID,
		MerchantID: invoice.MerchantID,
		Amount:     amount,
		Reason:     strings.TrimSpace(reason),
		Status:     domain.RefundRequested,
	})
	if err == nil {
		s.logger.Info("refund requested by payer", logx.Field("refund_id", refund.ID), logx.Field("invoice_id", invoice.ID), logx.Field("merchant_id", invoice.MerchantID))
		if auditErr := s.eventLogger.LogRefundEvent(ctx, "request_refund", map[string]any{
			"refund_id":     refund.ID,
			"invoice_id":    invoice.ID,
			"merchant_id":   invoice.MerchantID,
			"amount":        refund.Amount,
			"refund_status": refund.Status,
			"reason":        refund.Reason,
			"requested_by":  "payer",
		}); auditErr != nil {
			s.logger.Error("failed to write audit event", logx.Field("event_type", "request_refund"), logx.Field("error", auditErr.Error()))
		}
	}
	return invoice, refund, err
}

func (s *publicService) ExpireOverdueInvoices(ctx context.Context) error {
	return s.repo.ExpireOverdueInvoices(ctx, time.Now().UTC())
}
