package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"Payment-Sandbox-App/internal/httpapi/respond"
	"Payment-Sandbox-App/internal/repository"
)

type createAdminUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type updatePaymentIntentStatusRequest struct {
	Status string `json:"status"`
}

type reviewRefundRequest struct {
	Action string `json:"action"`
}

type processRefundRequest struct {
	Status string `json:"status"`
}

type updateTopupStatusRequest struct {
	Status string `json:"status"`
}

// HandleCreateAdminUser godoc
// @Summary Create admin user
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body createAdminUserRequest true "Create admin payload"
// @Success 201 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Router /api/v1/admin/users [post]
func (h *Handler) HandleCreateAdminUser(w http.ResponseWriter, r *http.Request) {
	var req createAdminUserRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !strings.Contains(req.Email, "@") {
		respond.Error(w, http.StatusBadRequest, "invalid email format")
		return
	}
	user, err := h.adminService.CreateAdminUser(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusCreated, respond.Envelope{"success": true, "data": user})
}

// HandleListPaymentIntents godoc
// @Summary List payment intents
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} respond.ErrorResponse
// @Router /api/v1/admin/payment-intents [get]
func (h *Handler) HandleListPaymentIntents(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination(r)
	intents, total, err := h.adminService.ListPaymentIntents(r.Context(), page, limit)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, paginated(page, limit, total, intents))
}

// HandleUpdatePaymentIntentStatus godoc
// @Summary Update payment intent status
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Payment Intent ID"
// @Param payload body updatePaymentIntentStatusRequest true "Update status payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/admin/payment-intents/{id} [patch]
func (h *Handler) HandleUpdatePaymentIntentStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req updatePaymentIntentStatusRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	intent, err := h.adminService.UpdatePaymentIntentStatus(r.Context(), id, req.Status)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "payment intent not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": intent})
}

// HandleListAdminRefunds godoc
// @Summary List refunds
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} respond.ErrorResponse
// @Router /api/v1/admin/refunds [get]
func (h *Handler) HandleListAdminRefunds(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination(r)
	refunds, total, err := h.adminService.ListRefunds(r.Context(), page, limit)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, paginated(page, limit, total, refunds))
}

// HandleReviewRefund godoc
// @Summary Review refund request
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Refund ID"
// @Param payload body reviewRefundRequest true "Review payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/admin/refunds/{id}/review [patch]
func (h *Handler) HandleReviewRefund(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req reviewRefundRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	refund, err := h.adminService.ReviewRefund(r.Context(), id, strings.EqualFold(req.Action, "APPROVE"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "refund not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": refund})
}

// HandleProcessRefund godoc
// @Summary Process refund
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Refund ID"
// @Param payload body processRefundRequest true "Process payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/admin/refunds/{id}/process [patch]
func (h *Handler) HandleProcessRefund(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req processRefundRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	refund, err := h.adminService.ProcessRefund(r.Context(), id, req.Status)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "refund not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": refund})
}

// HandleListAdminTopUps godoc
// @Summary List topups
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} respond.ErrorResponse
// @Router /api/v1/admin/topups [get]
func (h *Handler) HandleListAdminTopUps(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination(r)
	topups, total, err := h.adminService.ListTopUps(r.Context(), page, limit)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, paginated(page, limit, total, topups))
}

// HandleUpdateTopUpStatus godoc
// @Summary Update topup status
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Topup ID"
// @Param payload body updateTopupStatusRequest true "Update status payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/admin/topups/{id} [patch]
func (h *Handler) HandleUpdateTopUpStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req updateTopupStatusRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	topup, err := h.adminService.UpdateTopUpStatus(r.Context(), id, req.Status)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "topup not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": topup})
}

// HandleDashboard godoc
// @Summary Get dashboard stats
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param merchant_id query int false "Merchant ID"
// @Param date_from query string false "Date from (YYYY-MM-DD)"
// @Param date_to query string false "Date to (YYYY-MM-DD)"
// @Success 200 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Router /api/v1/admin/dashboard [get]
func (h *Handler) HandleDashboard(w http.ResponseWriter, r *http.Request) {
	var merchantID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("merchant_id")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			respond.Error(w, http.StatusBadRequest, "merchant_id must be numeric")
			return
		}
		merchantID = &id
	}
	stats, err := h.adminService.Dashboard(
		r.Context(),
		merchantID,
		strings.TrimSpace(r.URL.Query().Get("date_from")),
		strings.TrimSpace(r.URL.Query().Get("date_to")),
	)
	if err != nil {
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": stats})
}
