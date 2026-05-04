package service_test

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	"Payment-Sandbox-App/internal/auth"
	"Payment-Sandbox-App/internal/database"
	"Payment-Sandbox-App/internal/domain"
	"Payment-Sandbox-App/internal/logx"
	"Payment-Sandbox-App/internal/repository"
	"Payment-Sandbox-App/internal/service"
)

type testServices struct {
	auth     service.AuthService
	merchant service.MerchantService
	admin    service.AdminService
	public   service.PublicService
	store    *repository.Store
}

func TestCreateInvoiceRejectsPastDueDate(t *testing.T) {
	svcs := newTestServices(t)
	merchant := createMerchant(t, svcs.auth)

	_, err := svcs.merchant.CreateInvoice(context.Background(), merchant.ID, "Test", "Desc", 10000, time.Now().AddDate(0, 0, -1))
	if err == nil {
		t.Fatal("expected validation error for past due date")
	}
}

func TestUpdateTopUpStatusSuccessIncreasesWalletBalance(t *testing.T) {
	svcs := newTestServices(t)
	merchant := createMerchant(t, svcs.auth)

	topup, err := svcs.merchant.CreateTopUp(context.Background(), merchant.ID, 50000)
	if err != nil {
		t.Fatalf("create topup: %v", err)
	}

	updated, err := svcs.admin.UpdateTopUpStatus(context.Background(), topup.ID, domain.TopUpSuccess)
	if err != nil {
		t.Fatalf("update topup status: %v", err)
	}
	if updated.Status != domain.TopUpSuccess {
		t.Fatalf("unexpected topup status: %s", updated.Status)
	}

	user, err := svcs.store.GetUserByID(context.Background(), merchant.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.WalletBalance != 50000 {
		t.Fatalf("expected wallet balance 50000, got %d", user.WalletBalance)
	}
}

func TestProcessRefundSuccessDecreasesWalletBalance(t *testing.T) {
	svcs := newTestServices(t)
	merchant := createMerchant(t, svcs.auth)
	ctx := context.Background()

	topup, err := svcs.merchant.CreateTopUp(ctx, merchant.ID, 100000)
	if err != nil {
		t.Fatalf("create topup: %v", err)
	}
	if _, err := svcs.admin.UpdateTopUpStatus(ctx, topup.ID, domain.TopUpSuccess); err != nil {
		t.Fatalf("approve topup: %v", err)
	}

	invoice, err := svcs.merchant.CreateInvoice(ctx, merchant.ID, "Invoice", "Test invoice", 30000, time.Now().AddDate(0, 0, 1))
	if err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	_, intent, err := svcs.public.CreatePaymentIntent(ctx, invoice.PaymentToken, domain.PaymentMethodVADummy)
	if err != nil {
		t.Fatalf("create payment intent: %v", err)
	}
	if _, err := svcs.admin.UpdatePaymentIntentStatus(ctx, intent.ID, domain.PaymentSuccess); err != nil {
		t.Fatalf("set payment success: %v", err)
	}

	_, refund, err := svcs.public.RequestRefund(ctx, invoice.PaymentToken, 20000, "customer request")
	if err != nil {
		t.Fatalf("request refund: %v", err)
	}
	if _, err := svcs.admin.ReviewRefund(ctx, refund.ID, true); err != nil {
		t.Fatalf("approve refund: %v", err)
	}
	processed, err := svcs.admin.ProcessRefund(ctx, refund.ID, domain.RefundSuccess)
	if err != nil {
		t.Fatalf("process refund: %v", err)
	}
	if processed.Status != domain.RefundSuccess {
		t.Fatalf("unexpected refund status: %s", processed.Status)
	}

	user, err := svcs.store.GetUserByID(ctx, merchant.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.WalletBalance != 110000 {
		t.Fatalf("expected wallet balance 110000, got %d", user.WalletBalance)
	}
}

func TestRequestRefundRejectsWhenCumulativeAmountExceedsInvoice(t *testing.T) {
	svcs := newTestServices(t)
	merchant := createMerchant(t, svcs.auth)
	ctx := context.Background()

	topup, err := svcs.merchant.CreateTopUp(ctx, merchant.ID, 100000)
	if err != nil {
		t.Fatalf("create topup: %v", err)
	}
	if _, err := svcs.admin.UpdateTopUpStatus(ctx, topup.ID, domain.TopUpSuccess); err != nil {
		t.Fatalf("approve topup: %v", err)
	}

	invoice, err := svcs.merchant.CreateInvoice(ctx, merchant.ID, "Invoice", "Test invoice", 30000, time.Now().AddDate(0, 0, 1))
	if err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	_, intent, err := svcs.public.CreatePaymentIntent(ctx, invoice.PaymentToken, domain.PaymentMethodVADummy)
	if err != nil {
		t.Fatalf("create payment intent: %v", err)
	}
	if _, err := svcs.admin.UpdatePaymentIntentStatus(ctx, intent.ID, domain.PaymentSuccess); err != nil {
		t.Fatalf("set payment success: %v", err)
	}

	if _, _, err := svcs.public.RequestRefund(ctx, invoice.PaymentToken, 20000, "first refund"); err != nil {
		t.Fatalf("request first refund: %v", err)
	}
	if _, _, err := svcs.public.RequestRefund(ctx, invoice.PaymentToken, 15000, "second refund"); err == nil {
		t.Fatal("expected cumulative refund request to be rejected")
	}
}

func TestRefreshRotatesRefreshToken(t *testing.T) {
	svcs := newTestServices(t)
	session, err := svcs.auth.RegisterMerchant(context.Background(), "Merchant", "merchant@example.com", "password123")
	if err != nil {
		t.Fatalf("register merchant: %v", err)
	}

	refreshed, err := svcs.auth.Refresh(context.Background(), session.RefreshToken)
	if err != nil {
		t.Fatalf("refresh token: %v", err)
	}
	if refreshed.RefreshToken == session.RefreshToken {
		t.Fatal("expected refresh token rotation")
	}

	if _, err := svcs.auth.Refresh(context.Background(), session.RefreshToken); err == nil {
		t.Fatal("expected old refresh token to be rejected")
	}
}

func newTestServices(t *testing.T) testServices {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_DSN")
	}
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN or DATABASE_DSN to run DB integration tests with PostgreSQL")
	}

	db, err := database.Open(dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := database.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	st := repository.New(db)
	manager := auth.NewManager("test-secret", "test-issuer", time.Hour)
	logger := logx.New(io.Discard, "ERROR")
	return testServices{
		auth:     service.NewAuthService(st, manager, logger, 24*time.Hour),
		merchant: service.NewMerchantService(st, logger, service.NewNoopEventLogger()),
		admin:    service.NewAdminService(st, logger, service.NewNoopEventLogger()),
		public:   service.NewPublicService(st, logger, service.NewNoopEventLogger()),
		store:    st,
	}
}

func createMerchant(t *testing.T, authSvc service.AuthService) domain.User {
	t.Helper()

	result, err := authSvc.RegisterMerchant(context.Background(), "Merchant", "merchant@example.com", "password123")
	if err != nil {
		t.Fatalf("register merchant: %v", err)
	}
	return result.User
}
