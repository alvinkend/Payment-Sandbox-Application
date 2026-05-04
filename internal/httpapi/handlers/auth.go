package handlers

import (
	"errors"
	"net/http"
	"strings"

	"Payment-Sandbox-App/internal/httpapi/middleware"
	"Payment-Sandbox-App/internal/httpapi/respond"
	"Payment-Sandbox-App/internal/repository"
)

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// HandleRegister godoc
// @Summary Register merchant
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body registerRequest true "Register payload"
// @Success 201 {object} respond.ErrorResponse
// @Failure 400 {object} respond.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !strings.Contains(req.Email, "@") {
		respond.Error(w, http.StatusBadRequest, "invalid email format")
		return
	}
	result, err := h.authService.RegisterMerchant(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusCreated, respond.Envelope{"success": true, "data": result})
}

// HandleLogin godoc
// @Summary Login user
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body loginRequest true "Login payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 401 {object} respond.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": result})
}

// HandleRefresh godoc
// @Summary Refresh session
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body refreshRequest true "Refresh payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 401 {object} respond.ErrorResponse
// @Router /api/v1/auth/refresh [post]
func (h *Handler) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := h.authService.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": result})
}

// HandleLogout godoc
// @Summary Logout session
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body logoutRequest true "Logout payload"
// @Success 200 {object} respond.ErrorResponse
// @Failure 401 {object} respond.ErrorResponse
// @Router /api/v1/auth/logout [post]
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	var req logoutRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.authService.Logout(r.Context(), req.RefreshToken); err != nil {
		respondFromServiceError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": map[string]string{"message": "logged out"}})
}

// HandleMe godoc
// @Summary Get current user profile
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} respond.ErrorResponse
// @Failure 401 {object} respond.ErrorResponse
// @Failure 404 {object} respond.ErrorResponse
// @Router /api/v1/me [get]
func (h *Handler) HandleMe(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	user, err := h.authService.GetCurrentUser(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respond.Error(w, http.StatusNotFound, "user not found")
			return
		}
		internalServerError(w)
		return
	}
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": user})
}
