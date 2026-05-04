package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"Payment-Sandbox-App/internal/httpapi/middleware"
	"Payment-Sandbox-App/internal/httpapi/respond"
	"Payment-Sandbox-App/internal/repository"
)

type createTopUpRequest struct {
	Amount int64 `json:"amount"`
}

type createInvoiceRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
	DueDate     string `json:"due_date"`
}

type updateInvoiceRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
	DueDate     string `json:"due_date"`
}

// HandleMerchantWallet godoc
// @Summary Get merchant wallet balance
// @Tags Merchant
// @Produce json
// @Security BearerAuth
// @Success 200 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/merchant/wallet [get]
func (h *Handler) HandleMerchantWallet(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	user, err := h.merchantService.GetWallet(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "merchant not found")
			return
		}
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": map[string]any{"wallet_balance": user.WalletBalance}})
}

// HandleListWalletLedger godoc
// @Summary List merchant wallet ledger
// @Tags Merchant
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} respond.ErrorResponse
// @Router /api/v1/merchant/wallet/ledger [get]
func (h *Handler) HandleListWalletLedger(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	page, limit := pagination(r)
	ledger, total, err := h.merchantService.ListWalletLedger(r.Context(), claims.UserID, page, limit)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, paginated(page, limit, total, ledger))
}

// HandleCreateTopUp godoc
// @Summary Create topup request
// @Tags Merchant
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body createTopUpRequest true "Topup payload"
// @Success 201 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Router /api/v1/merchant/topups [post]
func (h *Handler) HandleCreateTopUp(w http.ResponseWriter, r *http.Request) {
	var req createTopUpRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	claims := middleware.ClaimsFromContext(r.Context())
	topup, err := h.merchantService.CreateTopUp(r.Context(), claims.UserID, req.Amount)
	if err != nil {
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusCreated, respond.Envelope{"success": true, "data": topup})
}

// HandleListMerchantTopUps godoc
// @Summary List merchant topups
// @Tags Merchant
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} respond.ErrorResponse
// @Router /api/v1/merchant/topups [get]
func (h *Handler) HandleListMerchantTopUps(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	page, limit := pagination(r)
	topups, total, err := h.merchantService.ListTopUps(r.Context(), claims.UserID, page, limit)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, paginated(page, limit, total, topups))
}

// HandleCreateInvoice godoc
// @Summary Create invoice
// @Tags Merchant
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body createInvoiceRequest true "Invoice payload"
// @Success 201 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Router /api/v1/merchant/invoices [post]
func (h *Handler) HandleCreateInvoice(w http.ResponseWriter, r *http.Request) {
	var req createInvoiceRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "due_date must use YYYY-MM-DD")
		return
	}
	claims := middleware.ClaimsFromContext(r.Context())
	invoice, err := h.merchantService.CreateInvoice(r.Context(), claims.UserID, req.Title, req.Description, req.Amount, dueDate)
	if err != nil {
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusCreated, respond.Envelope{"success": true, "data": invoice})
}

// HandleListInvoices godoc
// @Summary List merchant invoices
// @Tags Merchant
// @Produce json
// @Security BearerAuth
// @Param status query string false "Invoice status"
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} respond.ErrorResponse
// @Router /api/v1/merchant/invoices [get]
func (h *Handler) HandleListInvoices(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	page, limit := pagination(r)
	invoices, total, err := h.merchantService.ListInvoices(r.Context(), claims.UserID, strings.TrimSpace(r.URL.Query().Get("status")), page, limit)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, paginated(page, limit, total, invoices))
}

// HandleGetInvoice godoc
// @Summary Get merchant invoice by id
// @Tags Merchant
// @Produce json
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Success 200 {object} respond.ErrorResponse
// @Failure 403 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/merchant/invoices/{id} [get]
func (h *Handler) HandleGetInvoice(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	invoice, err := h.merchantService.GetInvoice(r.Context(), claims.UserID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "invoice not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": invoice})
}

// HandleUpdateInvoice godoc
// @Summary Update merchant invoice
// @Tags Merchant
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Param payload body updateInvoiceRequest true "Invoice payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Failure 403 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/merchant/invoices/{id} [put]
func (h *Handler) HandleUpdateInvoice(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req updateInvoiceRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "due_date must use YYYY-MM-DD")
		return
	}
	claims := middleware.ClaimsFromContext(r.Context())
	invoice, err := h.merchantService.UpdateInvoice(r.Context(), claims.UserID, id, req.Title, req.Description, req.Amount, dueDate)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "invoice not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": invoice})
}

// HandleDeleteInvoice godoc
// @Summary Delete merchant invoice
// @Tags Merchant
// @Produce json
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Success 200 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/merchant/invoices/{id} [delete]
func (h *Handler) HandleDeleteInvoice(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	claims := middleware.ClaimsFromContext(r.Context())
	if err := h.merchantService.DeleteInvoice(r.Context(), claims.UserID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "invoice not found")
			return
		}
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": map[string]string{"message": "invoice deleted"}})
}

// HandleListMerchantRefunds godoc
// @Summary List merchant refunds
// @Tags Merchant
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} respond.ErrorResponse
// @Router /api/v1/merchant/refunds [get]
func (h *Handler) HandleListMerchantRefunds(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	page, limit := pagination(r)
	refunds, total, err := h.merchantService.ListRefunds(r.Context(), claims.UserID, page, limit)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, paginated(page, limit, total, refunds))
}
