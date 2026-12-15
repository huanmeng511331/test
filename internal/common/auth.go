package common

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// Error code used by the login-state interceptor when the identity is missing.
const CodeUnauthorized = "TODO_003"

type userContextKey struct{}

// UserContext carries the identity resolved by the platform login interceptor.
// Business layers only read it; clients never supply these values in the body.
type UserContext struct {
	UserID   string
	TenantID int64
}

// WithUserContext returns a new context carrying the resolved user identity.
func WithUserContext(ctx context.Context, user UserContext) context.Context {
	return context.WithValue(ctx, userContextKey{}, user)
}

// UserFromContext extracts the resolved user identity from ctx.
func UserFromContext(ctx context.Context) (UserContext, bool) {
	user, ok := ctx.Value(userContextKey{}).(UserContext)
	if !ok || strings.TrimSpace(user.UserID) == "" {
		return UserContext{}, false
	}
	return user, true
}

// AuthInterceptor validates the login state injected by the platform gateway.
// Missing identity is rejected with TODO_003 before entering the business layer.
// When TODO_GATEWAY_SIGN_SECRET is configured, the platform gateway must sign
// X-User-Id/X-Tenant-Id with an HMAC header X-Gateway-Signature (hex), which
// prevents clients from forging identity headers when bypassing the gateway.
func AuthInterceptor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-Id"))
		if userID == "" {
			writeUnauthorized(w)
			return
		}

		tenantID := int64(0)
		if raw := strings.TrimSpace(r.Header.Get("X-Tenant-Id")); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				writeUnauthorized(w)
				return
			}
			tenantID = parsed
		}

		if secret := os.Getenv("TODO_GATEWAY_SIGN_SECRET"); secret != "" {
			signature := strings.TrimSpace(r.Header.Get("X-Gateway-Signature"))
			if !verifyGatewaySignature(secret, userID, r.Header.Get("X-Tenant-Id"), signature) {
				writeUnauthorized(w)
				return
			}
		}

		ctx := WithUserContext(r.Context(), UserContext{UserID: userID, TenantID: tenantID})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// verifyGatewaySignature checks HMAC-SHA256 over "userId:tenantId".
func verifyGatewaySignature(secret, userID, tenantID, signature string) bool {
	if signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(userID + ":" + tenantID))
	want := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(strings.ToLower(signature)))
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code": CodeUnauthorized,
		"msg":  "未登录或登录态失效",
		"data": nil,
	})
}
