package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"Payment-Sandbox-App/internal/httpapi/respond"
	"Payment-Sandbox-App/internal/logx"
	"golang.org/x/time/rate"
)

type rateLimitVisitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimitStore struct {
	mu       sync.Mutex
	visitors map[string]*rateLimitVisitor
}

func newRateLimitStore() *rateLimitStore {
	return &rateLimitStore{visitors: make(map[string]*rateLimitVisitor)}
}

func (s *rateLimitStore) getLimiter(key string, rps float64, burst int, now time.Time) *rate.Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()

	visitor, ok := s.visitors[key]
	if !ok {
		visitor = &rateLimitVisitor{
			limiter: rate.NewLimiter(rate.Limit(rps), burst),
		}
		s.visitors[key] = visitor
	}
	visitor.lastSeen = now

	// Opportunistic cleanup.
	expireBefore := now.Add(-15 * time.Minute)
	for k, v := range s.visitors {
		if v.lastSeen.Before(expireBefore) {
			delete(s.visitors, k)
		}
	}

	return visitor.limiter
}

func PublicRateLimit(
	rps float64,
	burst int,
	logger *logx.Logger,
	onDeny func(ctx context.Context, payload map[string]any) error,
) func(http.Handler) http.Handler {
	if rps <= 0 || burst <= 0 {
		return func(next http.Handler) http.Handler { return next }
	}

	store := newRateLimitStore()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			key := ip
			limiter := store.getLimiter(key, rps, burst, time.Now())
			if !limiter.Allow() {
				payload := map[string]any{
					"ip":            ip,
					"method":        r.Method,
					"path":          r.URL.Path,
					"payment_token": strings.TrimSpace(r.PathValue("token")),
					"user_agent":    r.UserAgent(),
				}
				if onDeny != nil {
					auditCtx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
					if err := onDeny(auditCtx, payload); err != nil && logger != nil {
						logger.Error("failed to write rate limit deny audit", logx.Field("error", err.Error()))
					}
					cancel()
				}
				respond.Error(w, http.StatusTooManyRequests, "too many requests")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
