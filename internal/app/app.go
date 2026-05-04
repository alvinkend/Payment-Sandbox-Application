package app

import (
	"context"
	"net/http"
	"strings"
	"time"

	"Payment-Sandbox-App/internal/audit"
	"Payment-Sandbox-App/internal/auth"
	"Payment-Sandbox-App/internal/config"
	"Payment-Sandbox-App/internal/database"
	apihandlers "Payment-Sandbox-App/internal/httpapi/handlers"
	apimiddleware "Payment-Sandbox-App/internal/httpapi/middleware"
	apiroutes "Payment-Sandbox-App/internal/httpapi/routes"
	"Payment-Sandbox-App/internal/logx"
	"Payment-Sandbox-App/internal/repository"
	"Payment-Sandbox-App/internal/service"
)

type App struct {
	closers []closer
	router  http.Handler
}

type closer interface {
	Close() error
}

func New(cfg config.Config, logger *logx.Logger) (*App, error) {
	db, err := database.Open(cfg.DatabaseDSN)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := database.Migrate(ctx, db); err != nil {
		return nil, err
	}

	eventLogger := service.NewNoopEventLogger()
	closers := []closer{db}
	if uri := strings.TrimSpace(cfg.MongoURI); uri != "" {
		mongoCtx, mongoCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer mongoCancel()

		mongoEventLogger, err := audit.Open(
			mongoCtx,
			uri,
			cfg.MongoDatabase,
			cfg.MongoInvoiceEventsCol,
			cfg.MongoTopUpEventsCol,
			cfg.MongoRefundEventsCol,
			cfg.MongoPaymentEventsCol,
			cfg.MongoInvoiceStateCol,
		)
		if err != nil {
			return nil, err
		}
		eventLogger = mongoEventLogger
		closers = append(closers, mongoEventLogger)
	}

	authManager := auth.NewManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL)
	st := repository.New(db)
	authService := service.NewAuthService(st, authManager, logger, cfg.RefreshTTL)
	merchantService := service.NewMerchantService(st, logger, eventLogger)
	adminService := service.NewAdminService(st, logger, eventLogger)
	publicService := service.NewPublicService(st, logger, eventLogger)
	if err := authService.SeedAdmin(ctx, cfg.SeedAdminEmail, cfg.SeedAdminPass); err != nil {
		return nil, err
	}

	handler := apihandlers.New(authService, merchantService, adminService, publicService, authManager)
	mux := http.NewServeMux()
	publicRateLimitMiddleware := apimiddleware.PublicRateLimit(
		cfg.PublicRateLimitRPS,
		cfg.PublicRateLimitBurst,
		logger,
		func(ctx context.Context, payload map[string]any) error {
			return eventLogger.LogPaymentEvent(ctx, "public_rate_limit_denied", payload)
		},
	)
	apiroutes.Register(mux, handler, publicRateLimitMiddleware)
	router := apimiddleware.CORS(cfg.CORSAllowedOrigins, cfg.CORSAllowCredentials)(mux)

	return &App{closers: closers, router: router}, nil
}

func (a *App) Router() http.Handler {
	return a.router
}

func (a *App) Close() error {
	var firstErr error
	for _, c := range a.closers {
		if err := c.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
