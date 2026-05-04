package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"Payment-Sandbox-App/internal/audit"
)

type Config struct {
	AppName               string
	HTTPAddr              string
	CORSAllowedOrigins    []string
	CORSAllowCredentials  bool
	DatabaseDSN           string
	MongoURI              string
	MongoDatabase         string
	MongoInvoiceEventsCol string
	MongoTopUpEventsCol   string
	MongoRefundEventsCol  string
	MongoPaymentEventsCol string
	MongoInvoiceStateCol  string
	JWTSecret             string
	JWTIssuer             string
	JWTTTL                time.Duration
	RefreshTTL            time.Duration
	PublicRateLimitRPS    float64
	PublicRateLimitBurst  int
	LogLevel              string
	SeedAdminEmail        string
	SeedAdminPass         string
}

func Load() Config {
	return Config{
		AppName:               getenv("APP_NAME", "payment-sandbox-app"),
		HTTPAddr:              getenv("HTTP_ADDR", ":8080"),
		CORSAllowedOrigins:    listEnv("CORS_ALLOWED_ORIGINS", []string{"http://localhost:5173", "http://127.0.0.1:5173"}),
		CORSAllowCredentials:  boolEnv("CORS_ALLOW_CREDENTIALS", false),
		DatabaseDSN:           getenv("DATABASE_DSN", "postgres://postgres:postgres@localhost:5432/payment_sandbox?sslmode=disable"),
		MongoURI:              getenv("MONGO_URI", ""),
		MongoDatabase:         getenv("MONGO_DATABASE", audit.DefaultDatabaseName),
		MongoInvoiceEventsCol: getenv("MONGO_INVOICE_EVENTS_COLLECTION", audit.DefaultInvoiceEventsCollection),
		MongoTopUpEventsCol:   getenv("MONGO_TOPUP_EVENTS_COLLECTION", audit.DefaultTopUpEventsCollection),
		MongoRefundEventsCol:  getenv("MONGO_REFUND_EVENTS_COLLECTION", audit.DefaultRefundEventsCollection),
		MongoPaymentEventsCol: getenv("MONGO_PAYMENT_EVENTS_COLLECTION", audit.DefaultPaymentEventsCollection),
		MongoInvoiceStateCol:  getenv("MONGO_INVOICE_STATE_COLLECTION", audit.DefaultInvoiceStateCollection),
		JWTSecret:             getenv("JWT_SECRET", "change-me-in-production"),
		JWTIssuer:             getenv("JWT_ISSUER", "payment-sandbox-app"),
		JWTTTL:                durationEnv("JWT_TTL", 24*time.Hour),
		RefreshTTL:            durationEnv("REFRESH_TOKEN_TTL", 168*time.Hour),
		PublicRateLimitRPS:    floatEnv("PUBLIC_RATE_LIMIT_RPS", 5),
		PublicRateLimitBurst:  intEnv("PUBLIC_RATE_LIMIT_BURST", 20),
		LogLevel:              strings.ToUpper(getenv("LOG_LEVEL", "INFO")),
		SeedAdminEmail:        getenv("SEED_ADMIN_EMAIL", "admin@sandbox.local"),
		SeedAdminPass:         getenv("SEED_ADMIN_PASSWORD", "admin12345"),
	}
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return value
}

func intEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func floatEnv(key string, fallback float64) float64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func boolEnv(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

func listEnv(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return append([]string(nil), fallback...)
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		out = append(out, value)
	}
	if len(out) == 0 {
		return append([]string(nil), fallback...)
	}
	return out
}
