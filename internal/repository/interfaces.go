package repository

import (
	"context"
	"time"

	"Payment-Sandbox-App/internal/domain"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, name, email, passwordHash, role string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUserByID(ctx context.Context, id int64) (domain.User, error)
	CreateRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) (domain.RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id int64) error
	RotateRefreshToken(ctx context.Context, currentHash, newHash string, newExpiresAt time.Time) (domain.RefreshToken, error)
}

type MerchantRepository interface {
	GetUserByID(ctx context.Context, id int64) (domain.User, error)
	CreateTopUp(ctx context.Context, topup domain.WalletTopUp) (domain.WalletTopUp, error)
	ListTopUps(ctx context.Context, merchantID *int64, page, limit int) ([]domain.WalletTopUp, int, error)
	CreateInvoice(ctx context.Context, invoice domain.Invoice) (domain.Invoice, error)
	UpdateInvoice(ctx context.Context, invoice domain.Invoice) error
	DeleteInvoice(ctx context.Context, id, merchantID int64) error
	GetInvoiceByID(ctx context.Context, id int64) (domain.Invoice, error)
	ListInvoices(ctx context.Context, merchantID int64, status string, page, limit int) ([]domain.Invoice, int, error)
	ListWalletLedger(ctx context.Context, merchantID int64, page, limit int) ([]domain.WalletLedgerEntry, int, error)
	ListRefunds(ctx context.Context, merchantID *int64, page, limit int) ([]domain.Refund, int, error)
}

type AdminRepository interface {
	CreateUser(ctx context.Context, name, email, passwordHash, role string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetTopUpByID(ctx context.Context, id int64) (domain.WalletTopUp, error)
	ListTopUps(ctx context.Context, merchantID *int64, page, limit int) ([]domain.WalletTopUp, int, error)
	ProcessTopUpStatus(ctx context.Context, topupID int64, status string, now time.Time) error
	GetPaymentIntentByID(ctx context.Context, id int64) (domain.PaymentIntent, error)
	ListPaymentIntents(ctx context.Context, page, limit int) ([]domain.PaymentIntent, int, error)
	ProcessPaymentIntentStatus(ctx context.Context, intentID int64, status string, now time.Time) error
	GetRefundByID(ctx context.Context, id int64) (domain.Refund, error)
	ListRefunds(ctx context.Context, merchantID *int64, page, limit int) ([]domain.Refund, int, error)
	ReviewRefundStatus(ctx context.Context, refundID int64, status string, now time.Time) error
	ProcessRefundStatus(ctx context.Context, refundID int64, status string, now time.Time) error
	DashboardStats(ctx context.Context, merchantID *int64, dateFrom, dateTo string) (domain.DashboardStats, error)
}

type PublicRepository interface {
	GetInvoiceByToken(ctx context.Context, token string) (domain.Invoice, error)
	CreatePaymentIntent(ctx context.Context, payment domain.PaymentIntent) (domain.PaymentIntent, error)
	CreateRefund(ctx context.Context, refund domain.Refund) (domain.Refund, error)
	GetReservedRefundAmountByInvoice(ctx context.Context, invoiceID int64) (int64, error)
	ExpireInvoiceByID(ctx context.Context, invoiceID int64, now time.Time) error
	ExpireOverdueInvoices(ctx context.Context, now time.Time) error
}

var (
	_ AuthRepository     = (*Store)(nil)
	_ MerchantRepository = (*Store)(nil)
	_ AdminRepository    = (*Store)(nil)
	_ PublicRepository   = (*Store)(nil)
)
