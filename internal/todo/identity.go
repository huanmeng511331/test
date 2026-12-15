package todo

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// 登录态请求头，由统一登录态体系注入；签名头用于校验登录态来源可信。
const (
	HeaderCreatorID = "X-Login-User"
	HeaderTenantID  = "X-Tenant-Id"
	HeaderLoginSign = "X-Login-Sign"
	LoginSecretEnv  = "TODO_LOGIN_SECRET"
	MaxCreatorLen   = 32
)

type identityContextKey struct{}

type traceIDContextKey struct{}

// Identity 身份与租户上下文，来自登录态。
type Identity struct {
	CreatorID string
	TenantID  int64
}

// WithIdentity 将身份上下文写入请求上下文。
func WithIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, identityContextKey{}, identity)
}

// IdentityFromContext 从请求上下文读取身份，不存在时返回 false。
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	identity, ok := ctx.Value(identityContextKey{}).(Identity)
	return identity, ok
}

// WithTraceID 将请求链路 ID 写入上下文。
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDContextKey{}, traceID)
}

// TraceIDFromContext 从上下文读取请求链路 ID，不存在时返回空串。
func TraceIDFromContext(ctx context.Context) string {
	traceID, _ := ctx.Value(traceIDContextKey{}).(string)
	return traceID
}

// SignIdentity 使用共享密钥对身份信息签名，供登录态体系注入与校验。
func SignIdentity(secret, creatorID string, tenantID int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(creatorID))
	mac.Write([]byte("|"))
	mac.Write([]byte(strconv.FormatInt(tenantID, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// ParseIdentity 从请求头解析并校验登录态，非法或签名不可信时返回 TODO_004。
func ParseIdentity(header http.Header) (Identity, error) {
	secret := os.Getenv(LoginSecretEnv)
	if secret == "" {
		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
	}
	creatorID := strings.TrimSpace(header.Get(HeaderCreatorID))
	if creatorID == "" || utf8.RuneCountInString(creatorID) > MaxCreatorLen {
		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
	}
	tenantID := DefaultTenantID
	if tenantRaw := strings.TrimSpace(header.Get(HeaderTenantID)); tenantRaw != "" {
		parsed, err := strconv.ParseInt(tenantRaw, 10, 64)
		if err != nil || parsed < 0 {
			return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
		}
		tenantID = parsed
	}
	sign := strings.TrimSpace(header.Get(HeaderLoginSign))
	if sign == "" {
		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
	}
	expected := SignIdentity(secret, creatorID, tenantID)
	if !hmac.Equal([]byte(sign), []byte(expected)) {
		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
	}
	return Identity{CreatorID: creatorID, TenantID: tenantID}, nil
}

// AuthInterceptor 全局登录态拦截器，校验通过后把身份注入上下文。
func AuthInterceptor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, err := ParseIdentity(r.Header)
		if err != nil {
			writeBizError(w, r.Context(), err)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithIdentity(r.Context(), identity)))
	})
}
