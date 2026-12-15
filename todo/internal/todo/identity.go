package todo

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// 网关透传的身份请求头名称。
const (
	HeaderTenantID  = "X-Tenant-Id"
	HeaderCreatorID = "X-Creator-Id"
	HeaderSignature = "X-Gateway-Signature"
)

// ErrGatewaySignatureInvalid 网关签名校验失败。
var ErrGatewaySignatureInvalid = errors.New("gateway signature invalid")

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

// GatewayVerifier 校验身份请求头是否由可信网关签发，防止直连伪造。
type GatewayVerifier interface {
	Verify(header http.Header, identity Identity) error
}

// NoopGatewayVerifier 不做额外校验，适用于已确认流量仅经可信网关的场景。
type NoopGatewayVerifier struct{}

// Verify 直接放行。
func (NoopGatewayVerifier) Verify(http.Header, Identity) error { return nil }

// HMACGatewayVerifier 基于共享密钥的网关签名校验，签名头为 X-Gateway-Signature，
// 签名内容为 "{creator_id}\n{tenant_id}" 的 HMAC-SHA256 十六进制摘要。
type HMACGatewayVerifier struct {
	secret []byte
}

// NewHMACGatewayVerifier 创建网关签名校验器。
func NewHMACGatewayVerifier(secret string) *HMACGatewayVerifier {
	return &HMACGatewayVerifier{secret: []byte(secret)}
}

// Verify 校验网关签名，不一致时返回 ErrGatewaySignatureInvalid。
func (v *HMACGatewayVerifier) Verify(header http.Header, identity Identity) error {
	signature := strings.TrimSpace(header.Get(HeaderSignature))
	if signature == "" {
		return ErrGatewaySignatureInvalid
	}
	mac := hmac.New(sha256.New, v.secret)
	mac.Write([]byte(identity.CreatorID + "\n" + strconv.FormatInt(identity.TenantID, 10)))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(strings.ToLower(signature)), []byte(expected)) {
		return ErrGatewaySignatureInvalid
	}
	return nil
}
