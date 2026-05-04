package audit

import (
	"context"
	"time"

	"Payment-Sandbox-App/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type MongoEventLogger struct {
	client          *mongo.Client
	invoiceEvents   *mongo.Collection
	topupEvents     *mongo.Collection
	refundEvents    *mongo.Collection
	paymentEvents   *mongo.Collection
	invoiceStateCol *mongo.Collection
}

func Open(ctx context.Context, uri, database, invoiceEvents, topupEvents, refundEvents, paymentEvents, invoiceStates string) (*MongoEventLogger, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}
	return &MongoEventLogger{
		client:          client,
		invoiceEvents:   client.Database(database).Collection(invoiceEvents),
		topupEvents:     client.Database(database).Collection(topupEvents),
		refundEvents:    client.Database(database).Collection(refundEvents),
		paymentEvents:   client.Database(database).Collection(paymentEvents),
		invoiceStateCol: client.Database(database).Collection(invoiceStates),
	}, nil
}

func (m *MongoEventLogger) LogInvoiceEvent(ctx context.Context, eventType string, payload map[string]any) error {
	_, err := m.invoiceEvents.InsertOne(ctx, bson.M{
		"event_type": eventType,
		"payload":    payload,
		"created_at": time.Now().UTC(),
	})
	return err
}

func (m *MongoEventLogger) LogTopUpEvent(ctx context.Context, eventType string, payload map[string]any) error {
	_, err := m.topupEvents.InsertOne(ctx, bson.M{
		"event_type": eventType,
		"payload":    payload,
		"created_at": time.Now().UTC(),
	})
	return err
}

func (m *MongoEventLogger) LogRefundEvent(ctx context.Context, eventType string, payload map[string]any) error {
	_, err := m.refundEvents.InsertOne(ctx, bson.M{
		"event_type": eventType,
		"payload":    payload,
		"created_at": time.Now().UTC(),
	})
	return err
}

func (m *MongoEventLogger) LogPaymentEvent(ctx context.Context, eventType string, payload map[string]any) error {
	_, err := m.paymentEvents.InsertOne(ctx, bson.M{
		"event_type": eventType,
		"payload":    payload,
		"created_at": time.Now().UTC(),
	})
	return err
}

func (m *MongoEventLogger) UpsertInvoiceState(ctx context.Context, invoice domain.Invoice, sourceAction string) error {
	filter := bson.M{
		"invoice_id": invoice.ID,
	}
	update := bson.M{
		"$set": bson.M{
			"invoice_id":     invoice.ID,
			"merchant_id":    invoice.MerchantID,
			"invoice_number": invoice.InvoiceNumber,
			"title":          invoice.Title,
			"description":    invoice.Description,
			"amount":         invoice.Amount,
			"status":         invoice.Status,
			"due_date":       invoice.DueDate,
			"source_action":  sourceAction,
			"updated_at":     invoice.UpdatedAt,
			"synced_at":      time.Now().UTC(),
		},
	}
	_, err := m.invoiceStateCol.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	return err
}

func (m *MongoEventLogger) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}
