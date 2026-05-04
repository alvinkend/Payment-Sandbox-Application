package handlers

import (
	"errors"
	"net/http"

	"Payment-Sandbox-App/internal/httpapi/respond"
	"Payment-Sandbox-App/internal/repository"
)

type createPaymentIntentRequest struct {
	Method string `json:"method"`
}

type requestRefundPublicRequest struct {
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}

// HandlePublicInvoice godoc
// @Summary Get public invoice
// @Tags Public
// @Produce json
// @Param token path string true "Payment token"
// @Success 200 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /public/pay/{token} [get]
func (h *Handler) HandlePublicInvoice(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	invoice, err := h.publicService.GetPublicInvoice(r.Context(), token)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "invoice not found")
			return
		}
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": invoice})
}

// HandleCreatePaymentIntent godoc
// @Summary Create payment intent from public invoice
// @Tags Public
// @Accept json
// @Produce json
// @Param token path string true "Payment token"
// @Param payload body createPaymentIntentRequest true "Create payment intent payload"
// @Success 201 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /public/pay/{token}/intents [post]
func (h *Handler) HandleCreatePaymentIntent(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	var req createPaymentIntentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	invoice, intent, err := h.publicService.CreatePaymentIntent(r.Context(), token, req.Method)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "invoice not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusCreated, respond.Envelope{"success": true, "data": map[string]any{"invoice": invoice, "payment_intent": intent}})
}

// HandleRequestRefundPublic godoc
// @Summary Request refund from public invoice
// @Tags Public
// @Accept json
// @Produce json
// @Param token path string true "Payment token"
// @Param payload body requestRefundPublicRequest true "Request refund payload"
// @Success 201 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /public/pay/{token}/refunds [post]
func (h *Handler) HandleRequestRefundPublic(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	var req requestRefundPublicRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	invoice, refund, err := h.publicService.RequestRefund(r.Context(), token, req.Amount, req.Reason)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "invoice not found")
			return
		}
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusCreated, respond.Envelope{"success": true, "data": map[string]any{"invoice": invoice, "refund": refund}})
}
