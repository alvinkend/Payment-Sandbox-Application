package service

import (
	"context"

	"Payment-Sandbox-App/internal/domain"
)

type EventLogger interface {
	LogInvoiceEvent(ctx context.Context, eventType string, payload map[string]any) error
	LogTopUpEvent(ctx context.Context, eventType string, payload map[string]any) error
	LogRefundEvent(ctx context.Context, eventType string, payload map[string]any) error
	LogPaymentEvent(ctx context.Context, eventType string, payload map[string]any) error
	UpsertInvoiceState(ctx context.Context, invoice domain.Invoice, sourceAction string) error
}

type noopEventLogger struct{}

func NewNoopEventLogger() EventLogger {
	return noopEventLogger{}
}

func (noopEventLogger) LogInvoiceEvent(_ context.Context, _ string, _ map[string]any) error {
	return nil
}

func (noopEventLogger) LogTopUpEvent(_ context.Context, _ string, _ map[string]any) error {
	return nil
}

func (noopEventLogger) LogRefundEvent(_ context.Context, _ string, _ map[string]any) error {
	return nil
}

func (noopEventLogger) LogPaymentEvent(_ context.Context, _ string, _ map[string]any) error {
	return nil
}

func (noopEventLogger) UpsertInvoiceState(_ context.Context, _ domain.Invoice, _ string) error {
	return nil
}
