package todo

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// 登录态请求头，由统一登录态体系注入。
const (
	HeaderCreatorID = "X-Login-User"
	HeaderTenantID  = "X-Tenant-Id"
	MaxCreatorLen   = 32
)

type identityContextKey struct{}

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

// ParseIdentity 从请求头解析登录态，非法时返回 TODO_004。
func ParseIdentity(header http.Header) (Identity, error) {
	creatorID := strings.TrimSpace(header.Get(HeaderCreatorID))
	if creatorID == "" || len(creatorID) > MaxCreatorLen {
		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
	}
	tenantRaw := strings.TrimSpace(header.Get(HeaderTenantID))
	if tenantRaw == "" {
		return Identity{CreatorID: creatorID, TenantID: DefaultTenantID}, nil
	}
	tenantID, err := strconv.ParseInt(tenantRaw, 10, 64)
	if err != nil || tenantID < 0 {
		return Identity{}, NewBizError(CodeTodo004, MsgTodo004)
	}
	return Identity{CreatorID: creatorID, TenantID: tenantID}, nil
}

// AuthInterceptor 全局登录态拦截器，校验通过后把身份注入上下文。
func AuthInterceptor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, err := ParseIdentity(r.Header)
		if err != nil {
			writeBizError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithIdentity(r.Context(), identity)))
	})
}
