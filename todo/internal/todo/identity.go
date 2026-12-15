package todo

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// 网关透传的身份请求头名称。
const (
	HeaderTenantID  = "X-Tenant-Id"
	HeaderCreatorID = "X-Creator-Id"
)

// Identity 请求身份上下文，来源为网关透传的登录态。
type Identity struct {
	TenantID  int64
	CreatorID string
}

type identityContextKey struct{}

// WithIdentity 将身份信息写入 context。
func WithIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, identityContextKey{}, identity)
}

// IdentityProvider 读取当前请求身份上下文。
type IdentityProvider interface {
	GetIdentity(ctx context.Context) (Identity, error)
}

// ContextIdentityProvider 从 context 读取网关透传的身份信息。
type ContextIdentityProvider struct{}

// GetIdentity 读取 context 中的身份信息，缺失时返回 TODO_006。
func (ContextIdentityProvider) GetIdentity(ctx context.Context) (Identity, error) {
	identity, ok := ctx.Value(identityContextKey{}).(Identity)
	if !ok || strings.TrimSpace(identity.CreatorID) == "" || identity.TenantID < 0 {
		return Identity{}, ErrIdentityMissing()
	}
	return identity, nil
}

// IdentityFromHeaders 从网关透传请求头解析身份信息，解析失败返回 TODO_006。
func IdentityFromHeaders(header http.Header) (Identity, error) {
	creatorID := strings.TrimSpace(header.Get(HeaderCreatorID))
	if creatorID == "" || utf8.RuneCountInString(creatorID) > 64 {
		return Identity{}, ErrIdentityMissing()
	}
	tenantID := int64(0)
	if raw := strings.TrimSpace(header.Get(HeaderTenantID)); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 0 {
			return Identity{}, ErrIdentityMissing()
		}
		tenantID = parsed
	}
	return Identity{TenantID: tenantID, CreatorID: creatorID}, nil
}
