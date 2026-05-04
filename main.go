package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Payment-Sandbox-App/internal/app"
	"Payment-Sandbox-App/internal/config"
	"Payment-Sandbox-App/internal/logx"
)

// @title Payment Sandbox App API
// @version 1.0
// @description API for payment sandbox simulation.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()

	logger := logx.New(os.Stdout, cfg.LogLevel)

	application, err := app.New(cfg, logger)
	if err != nil {
		logger.Error("failed to initialize application", logx.Field("error", err.Error()))
		os.Exit(1)
	}
	defer application.Close()

	server := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      application.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server started", logx.Field("addr", cfg.HTTPAddr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server stopped unexpectedly", logx.Field("error", err.Error()))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", logx.Field("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("server stopped")
}
