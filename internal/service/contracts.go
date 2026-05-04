package service

import (
	"context"
	"time"

	"Payment-Sandbox-App/internal/domain"
)

type AuthService interface {
	RegisterMerchant(ctx context.Context, name, email, password string) (AuthResult, error)
	Login(ctx context.Context, email, password string) (AuthResult, error)
	Refresh(ctx context.Context, refreshToken string) (AuthResult, error)
	Logout(ctx context.Context, refreshToken string) error
	GetCurrentUser(ctx context.Context, userID int64) (domain.User, error)
	SeedAdmin(ctx context.Context, email, password string) error
}

type MerchantService interface {
	GetWallet(ctx context.Context, merchantID int64) (domain.User, error)
	ListWalletLedger(ctx context.Context, merchantID int64, page, limit int) ([]domain.WalletLedgerEntry, int, error)
	CreateTopUp(ctx context.Context, merchantID int64, amount int64) (domain.WalletTopUp, error)
	ListTopUps(ctx context.Context, merchantID int64, page, limit int) ([]domain.WalletTopUp, int, error)
	CreateInvoice(ctx context.Context, merchantID int64, title, description string, amount int64, dueDate time.Time) (domain.Invoice, error)
	ListInvoices(ctx context.Context, merchantID int64, status string, page, limit int) ([]domain.Invoice, int, error)
	GetInvoice(ctx context.Context, merchantID, invoiceID int64) (domain.Invoice, error)
	UpdateInvoice(ctx context.Context, merchantID, invoiceID int64, title, description string, amount int64, dueDate time.Time) (domain.Invoice, error)
	DeleteInvoice(ctx context.Context, merchantID, invoiceID int64) error
	ListRefunds(ctx context.Context, merchantID int64, page, limit int) ([]domain.Refund, int, error)
}

type AdminService interface {
	CreateAdminUser(ctx context.Context, name, email, password string) (domain.User, error)
	ListTopUps(ctx context.Context, page, limit int) ([]domain.WalletTopUp, int, error)
	UpdateTopUpStatus(ctx context.Context, topupID int64, status string) (domain.WalletTopUp, error)
	ListPaymentIntents(ctx context.Context, page, limit int) ([]domain.PaymentIntent, int, error)
	UpdatePaymentIntentStatus(ctx context.Context, intentID int64, status string) (domain.PaymentIntent, error)
	ListRefunds(ctx context.Context, page, limit int) ([]domain.Refund, int, error)
	ReviewRefund(ctx context.Context, refundID int64, approve bool) (domain.Refund, error)
	ProcessRefund(ctx context.Context, refundID int64, status string) (domain.Refund, error)
	Dashboard(ctx context.Context, merchantID *int64, dateFrom, dateTo string) (domain.DashboardStats, error)
}

type PublicService interface {
	GetPublicInvoice(ctx context.Context, token string) (domain.Invoice, error)
	CreatePaymentIntent(ctx context.Context, token, method string) (domain.Invoice, domain.PaymentIntent, error)
	RequestRefund(ctx context.Context, token string, amount int64, reason string) (domain.Invoice, domain.Refund, error)
}
