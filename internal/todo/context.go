package todo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

type contextKey int

const (
	tenantContextKey contextKey = iota
	traceIDContextKey
)

// WithTenantContext 由全局登录态拦截器将登录态租户信息写入上下文。
func WithTenantContext(ctx context.Context, tenant TenantContext) context.Context {
	return context.WithValue(ctx, tenantContextKey, tenant)
}

// TenantFromContext 从上下文读取登录态租户信息。
func TenantFromContext(ctx context.Context) (TenantContext, bool) {
	tenant, ok := ctx.Value(tenantContextKey).(TenantContext)
	return tenant, ok
}

// WithTraceID 将请求追踪标识写入上下文，供日志打印。
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDContextKey, traceID)
}

// TraceIDFromContext 从上下文读取请求追踪标识，不存在时返回空串。
func TraceIDFromContext(ctx context.Context) string {
	traceID, _ := ctx.Value(traceIDContextKey).(string)
	return traceID
}

// newTraceID 生成 16 字节随机追踪标识的十六进制表示。
func newTraceID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return hex.EncodeToString(buf)
}
