package domain

import "time"

const (
	RoleMerchant = "MERCHANT"
	RoleAdmin    = "ADMIN"
)

const (
	InvoicePending = "PENDING"
	InvoicePaid    = "PAID"
	InvoiceExpired = "EXPIRED"
)

const (
	PaymentMethodWallet       = "WALLET"
	PaymentMethodVADummy      = "VA_DUMMY"
	PaymentMethodEWalletDummy = "EWALLET_DUMMY"
)

const (
	PaymentPending = "PENDING"
	PaymentSuccess = "SUCCESS"
	PaymentFailed  = "FAILED"
)

const (
	RefundRequested = "REQUESTED"
	RefundApproved  = "APPROVED"
	RefundRejected  = "REJECTED"
	RefundSuccess   = "SUCCESS"
	RefundFailed    = "FAILED"
)

const (
	TopUpPending = "PENDING"
	TopUpSuccess = "SUCCESS"
	TopUpFailed  = "FAILED"
)

type User struct {
	ID            int64     `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	PasswordHash  string    `json:"-"`
	Role          string    `json:"role"`
	WalletBalance int64     `json:"wallet_balance"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Invoice struct {
	ID            int64     `json:"id"`
	MerchantID    int64     `json:"merchant_id"`
	InvoiceNumber string    `json:"invoice_number"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Amount        int64     `json:"amount"`
	Status        string    `json:"status"`
	DueDate       time.Time `json:"due_date"`
	PaymentToken  string    `json:"payment_token"`
	PaymentLink   string    `json:"payment_link"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PaymentIntent struct {
	ID            int64      `json:"id"`
	InvoiceID     int64      `json:"invoice_id"`
	Method        string     `json:"method"`
	Status        string     `json:"status"`
	Amount        int64      `json:"amount"`
	FailureReason *string    `json:"failure_reason,omitempty"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type Refund struct {
	ID            int64      `json:"id"`
	InvoiceID     int64      `json:"invoice_id"`
	MerchantID    int64      `json:"merchant_id"`
	Amount        int64      `json:"amount"`
	Reason        string     `json:"reason"`
	Status        string     `json:"status"`
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`
	ProcessedAt   *time.Time `json:"processed_at,omitempty"`
	FailureReason *string    `json:"failure_reason,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type WalletTopUp struct {
	ID            int64      `json:"id"`
	MerchantID    int64      `json:"merchant_id"`
	Amount        int64      `json:"amount"`
	Status        string     `json:"status"`
	FailureReason *string    `json:"failure_reason,omitempty"`
	ProcessedAt   *time.Time `json:"processed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type WalletLedgerEntry struct {
	ID            int64     `json:"id"`
	MerchantID    int64     `json:"merchant_id"`
	SourceType    string    `json:"source_type"`
	SourceID      int64     `json:"source_id"`
	Direction     string    `json:"direction"`
	Amount        int64     `json:"amount"`
	BalanceBefore int64     `json:"balance_before"`
	BalanceAfter  int64     `json:"balance_after"`
	CreatedAt     time.Time `json:"created_at"`
}

type RefreshToken struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type DashboardStats struct {
	TotalInvoices         int64 `json:"total_invoices"`
	TotalPaid             int64 `json:"total_paid"`
	TotalFailed           int64 `json:"total_failed"`
	TotalExpired          int64 `json:"total_expired"`
	TotalTransactionValue int64 `json:"total_transaction_value"`
	TotalRefundValue      int64 `json:"total_refund_value"`
}

type Pagination struct {
	Page    int  `json:"page"`
	Limit   int  `json:"limit"`
	Total   int  `json:"total"`
	HasNext bool `json:"has_next"`
}
