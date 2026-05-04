package handlers

import (
	"Payment-Sandbox-App/internal/auth"
	"Payment-Sandbox-App/internal/service"
)

type Handler struct {
	authService     service.AuthService
	merchantService service.MerchantService
	adminService    service.AdminService
	publicService   service.PublicService
	auth            *auth.Manager
}

func New(
	authService service.AuthService,
	merchantService service.MerchantService,
	adminService service.AdminService,
	publicService service.PublicService,
	authManager *auth.Manager,
) *Handler {
	return &Handler{
		authService:     authService,
		merchantService: merchantService,
		adminService:    adminService,
		publicService:   publicService,
		auth:            authManager,
	}
}

func (h *Handler) AuthManager() *auth.Manager {
	return h.auth
}
