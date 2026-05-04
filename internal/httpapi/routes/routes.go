package routes

import (
	"net/http"

	"Payment-Sandbox-App/internal/domain"
	"Payment-Sandbox-App/internal/httpapi/handlers"
	"Payment-Sandbox-App/internal/httpapi/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func Register(mux *http.ServeMux, h *handlers.Handler, publicMiddleware func(http.Handler) http.Handler) {
	if publicMiddleware == nil {
		publicMiddleware = func(next http.Handler) http.Handler { return next }
	}

	mux.HandleFunc("GET /healthz", h.HandleHealth)
	mux.HandleFunc("POST /api/v1/auth/register", h.HandleRegister)
	mux.HandleFunc("POST /api/v1/auth/login", h.HandleLogin)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.HandleRefresh)
	mux.HandleFunc("POST /api/v1/auth/logout", h.HandleLogout)
	mux.HandleFunc("GET /docs/swagger.yaml", h.HandleSwaggerSpec)
	mux.Handle("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("/docs/swagger.yaml"),
	))
	mux.Handle("GET /public/pay/{token}", publicMiddleware(http.HandlerFunc(h.HandlePublicInvoice)))
	mux.Handle("POST /public/pay/{token}/intents", publicMiddleware(http.HandlerFunc(h.HandleCreatePaymentIntent)))
	mux.Handle("POST /public/pay/{token}/refunds", publicMiddleware(http.HandlerFunc(h.HandleRequestRefundPublic)))

	authenticated := middleware.Authenticate(h.AuthManager())
	merchantOnly := middleware.RequireRole(domain.RoleMerchant)
	adminOnly := middleware.RequireRole(domain.RoleAdmin)

	mux.Handle("GET /api/v1/me", authenticated(http.HandlerFunc(h.HandleMe)))
	mux.Handle("GET /api/v1/merchant/wallet", authenticated(merchantOnly(http.HandlerFunc(h.HandleMerchantWallet))))
	mux.Handle("GET /api/v1/merchant/wallet/ledger", authenticated(merchantOnly(http.HandlerFunc(h.HandleListWalletLedger))))
	mux.Handle("GET /api/v1/merchant/topups", authenticated(merchantOnly(http.HandlerFunc(h.HandleListMerchantTopUps))))
	mux.Handle("POST /api/v1/merchant/topups", authenticated(merchantOnly(http.HandlerFunc(h.HandleCreateTopUp))))
	mux.Handle("GET /api/v1/merchant/invoices", authenticated(merchantOnly(http.HandlerFunc(h.HandleListInvoices))))
	mux.Handle("POST /api/v1/merchant/invoices", authenticated(merchantOnly(http.HandlerFunc(h.HandleCreateInvoice))))
	mux.Handle("GET /api/v1/merchant/invoices/{id}", authenticated(merchantOnly(http.HandlerFunc(h.HandleGetInvoice))))
	mux.Handle("PUT /api/v1/merchant/invoices/{id}", authenticated(merchantOnly(http.HandlerFunc(h.HandleUpdateInvoice))))
	mux.Handle("DELETE /api/v1/merchant/invoices/{id}", authenticated(merchantOnly(http.HandlerFunc(h.HandleDeleteInvoice))))
	mux.Handle("GET /api/v1/merchant/refunds", authenticated(merchantOnly(http.HandlerFunc(h.HandleListMerchantRefunds))))

	mux.Handle("GET /api/v1/admin/topups", authenticated(adminOnly(http.HandlerFunc(h.HandleListAdminTopUps))))
	mux.Handle("POST /api/v1/admin/users", authenticated(adminOnly(http.HandlerFunc(h.HandleCreateAdminUser))))
	mux.Handle("PATCH /api/v1/admin/topups/{id}", authenticated(adminOnly(http.HandlerFunc(h.HandleUpdateTopUpStatus))))
	mux.Handle("GET /api/v1/admin/payment-intents", authenticated(adminOnly(http.HandlerFunc(h.HandleListPaymentIntents))))
	mux.Handle("PATCH /api/v1/admin/payment-intents/{id}", authenticated(adminOnly(http.HandlerFunc(h.HandleUpdatePaymentIntentStatus))))
	mux.Handle("GET /api/v1/admin/refunds", authenticated(adminOnly(http.HandlerFunc(h.HandleListAdminRefunds))))
	mux.Handle("PATCH /api/v1/admin/refunds/{id}/review", authenticated(adminOnly(http.HandlerFunc(h.HandleReviewRefund))))
	mux.Handle("PATCH /api/v1/admin/refunds/{id}/process", authenticated(adminOnly(http.HandlerFunc(h.HandleProcessRefund))))
	mux.Handle("GET /api/v1/admin/dashboard", authenticated(adminOnly(http.HandlerFunc(h.HandleDashboard))))
}
