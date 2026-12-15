package service

import "context"

type userContextKey struct{}

// UserIdentity 表示网关透传的登录用户身份。
type UserIdentity struct {
	TenantID int64
	UserID   int64
}

// WithUserIdentity 将用户身份写入上下文，供业务层读取。
func WithUserIdentity(ctx context.Context, identity UserIdentity) context.Context {
	return context.WithValue(ctx, userContextKey{}, identity)
}

// UserIdentityFromContext 读取上下文中的用户身份。
func UserIdentityFromContext(ctx context.Context) (UserIdentity, bool) {
	identity, ok := ctx.Value(userContextKey{}).(UserIdentity)
	if !ok || identity.UserID <= 0 {
		return UserIdentity{}, false
	}
	return identity, true
}
