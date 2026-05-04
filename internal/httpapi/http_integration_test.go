package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"Payment-Sandbox-App/internal/app"
	"Payment-Sandbox-App/internal/config"
	"Payment-Sandbox-App/internal/logx"
)

func TestAuthRefreshLogoutFlow(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_DSN")
	}
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN or DATABASE_DSN to run HTTP integration test with PostgreSQL")
	}

	cfg := config.Config{
		AppName:        "payment-sandbox-app-test",
		HTTPAddr:       ":0",
		DatabaseDSN:    dsn,
		JWTSecret:      "test-secret",
		JWTIssuer:      "test-issuer",
		JWTTTL:         0,
		RefreshTTL:     0,
		LogLevel:       "ERROR",
		SeedAdminEmail: "admin@sandbox.local",
		SeedAdminPass:  "admin12345",
	}
	cfg.JWTTTL = mustDuration("1h")
	cfg.RefreshTTL = mustDuration("24h")

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime caller failed")
	}
	projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(currentFile)))
	if err := os.Chdir(projectRoot); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer os.Chdir(oldWD)

	application, err := app.New(cfg, logx.New(io.Discard, "ERROR"))
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	defer application.Close()
	handler := application.Router()

	registerBody := map[string]any{
		"name":     "Merchant Test",
		"email":    "merchant@test.local",
		"password": "password123",
	}
	registerResp := postJSON(t, handler, "/api/v1/auth/register", registerBody, "")
	if registerResp.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d", registerResp.StatusCode)
	}
	session := decodeSession(t, registerResp.Body)
	if session.Data.RefreshToken == "" || session.Data.AccessToken == "" {
		t.Fatal("expected access and refresh token")
	}

	refreshResp := postJSON(t, handler, "/api/v1/auth/refresh", map[string]any{
		"refresh_token": session.Data.RefreshToken,
	}, "")
	if refreshResp.StatusCode != http.StatusOK {
		t.Fatalf("refresh status = %d", refreshResp.StatusCode)
	}
	refreshed := decodeSession(t, refreshResp.Body)
	if refreshed.Data.RefreshToken == session.Data.RefreshToken {
		t.Fatal("expected rotated refresh token")
	}

	meResp := get(t, handler, "/api/v1/me", "Bearer "+refreshed.Data.AccessToken)
	if meResp.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d", meResp.StatusCode)
	}

	logoutResp := postJSON(t, handler, "/api/v1/auth/logout", map[string]any{
		"refresh_token": refreshed.Data.RefreshToken,
	}, "")
	if logoutResp.StatusCode != http.StatusOK {
		t.Fatalf("logout status = %d", logoutResp.StatusCode)
	}

	reuseResp := postJSON(t, handler, "/api/v1/auth/refresh", map[string]any{
		"refresh_token": refreshed.Data.RefreshToken,
	}, "")
	if reuseResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected logout to revoke refresh token, got %d", reuseResp.StatusCode)
	}

	docsResp := get(t, handler, "/docs/swagger.yaml", "")
	if docsResp.StatusCode != http.StatusOK {
		t.Fatalf("docs status = %d", docsResp.StatusCode)
	}
}

type sessionEnvelope struct {
	Success bool `json:"success"`
	Data    struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	} `json:"data"`
}

func decodeSession(t *testing.T, body io.ReadCloser) sessionEnvelope {
	t.Helper()
	defer body.Close()
	var resp sessionEnvelope
	if err := json.NewDecoder(body).Decode(&resp); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	return resp
}

func postJSON(t *testing.T, handler http.Handler, path string, payload any, authz string) *http.Response {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, path, bytes.NewReader(data))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	return execute(handler, req)
}

func get(t *testing.T, handler http.Handler, path, authz string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	return execute(handler, req)
}

func execute(handler http.Handler, req *http.Request) *http.Response {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder.Result()
}

func mustDuration(raw string) (d time.Duration) {
	d, _ = time.ParseDuration(raw)
	return d
}
