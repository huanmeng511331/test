package todo

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 网关注入的可信登录态请求头。
const (
	HeaderUserID        = "X-User-Id"
	HeaderTenantID      = "X-Tenant-Id"
	HeaderPermissions   = "X-Permissions"
	HeaderAuthTimestamp = "X-Auth-Timestamp"
	HeaderAuthSignature = "X-Auth-Signature"

	// maxAuthClockSkew 登录态签名允许的最大时钟偏差，超出视为重放/过期。
	maxAuthClockSkew = 5 * time.Minute
)

// GatewayAuthenticator 基于 HMAC-SHA256 签名校验网关透传的登录态，拒绝客户端伪造头。
type GatewayAuthenticator struct {
	secret []byte
	now    func() time.Time
}

// NewGatewayAuthenticator 创建基于共享密钥验签的登录态解析器；密钥为空时拒绝所有请求。
func NewGatewayAuthenticator(secret string) *GatewayAuthenticator {
	return &GatewayAuthenticator{
		secret: []byte(secret),
		now:    time.Now,
	}
}

// Authenticate 校验 X-Auth-Signature 签名与时间戳后解析登录态。
func (a *GatewayAuthenticator) Authenticate(r *http.Request) (AuthContext, bool) {
	if len(a.secret) == 0 {
		return AuthContext{}, false
	}
	userIDRaw := strings.TrimSpace(r.Header.Get(HeaderUserID))
	tenantIDRaw := strings.TrimSpace(r.Header.Get(HeaderTenantID))
	permissionsRaw := strings.TrimSpace(r.Header.Get(HeaderPermissions))
	timestampRaw := strings.TrimSpace(r.Header.Get(HeaderAuthTimestamp))
	signature := strings.TrimSpace(r.Header.Get(HeaderAuthSignature))
	if userIDRaw == "" || tenantIDRaw == "" || timestampRaw == "" || signature == "" {
		return AuthContext{}, false
	}

	expected := gatewaySignature(a.secret, userIDRaw, tenantIDRaw, permissionsRaw, timestampRaw)
	if !hmac.Equal([]byte(signature), []byte(expected)) {
		return AuthContext{}, false
	}

	timestamp, err := strconv.ParseInt(timestampRaw, 10, 64)
	if err != nil {
		return AuthContext{}, false
	}
	if a.now().Sub(time.Unix(timestamp, 0)).Abs() > maxAuthClockSkew {
		return AuthContext{}, false
	}

	userID, err := strconv.ParseInt(userIDRaw, 10, 64)
	if err != nil || userID <= 0 {
		return AuthContext{}, false
	}
	tenantID, err := strconv.ParseInt(tenantIDRaw, 10, 64)
	if err != nil || tenantID < 0 {
		return AuthContext{}, false
	}

	permissions := make([]string, 0)
	if permissionsRaw != "" {
		for _, p := range strings.Split(permissionsRaw, ",") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				permissions = append(permissions, trimmed)
			}
		}
	}
	return AuthContext{UserID: userID, TenantID: tenantID, Permissions: permissions}, true
}

// gatewaySignature 按固定顺序拼接字段后计算 HMAC-SHA256 十六进制签名。
func gatewaySignature(secret []byte, userID, tenantID, permissions, timestamp string) string {
	mac := hmac.New(sha256.New, secret)
	parts := []string{userID, tenantID, permissions, timestamp}
	for i, part := range parts {
		if i > 0 {
			mac.Write([]byte{'\n'})
		}
		mac.Write([]byte(part))
	}
	return hex.EncodeToString(mac.Sum(nil))
}
