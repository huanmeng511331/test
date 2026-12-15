package todo

import (
	"net/http"
	"strconv"
	"strings"
)

// HeaderUserID 网关注入的用户 ID 请求头。
const HeaderUserID = "X-User-Id"

// HeaderTenantID 网关注入的租户 ID 请求头。
const HeaderTenantID = "X-Tenant-Id"

// ParseIdentity 从请求头解析身份上下文，缺失或非法返回 SUPPORT_001。
func ParseIdentity(header http.Header) (Identity, error) {
	userID, err := parsePositiveID(header.Get(HeaderUserID))
	if err != nil {
		return Identity{}, NewBizError(CodeSupport001, "缺少或非法身份上下文")
	}
	tenantID, err := parsePositiveID(header.Get(HeaderTenantID))
	if err != nil {
		return Identity{}, NewBizError(CodeSupport001, "缺少或非法身份上下文")
	}
	return Identity{UserID: userID, TenantID: tenantID}, nil
}

func parsePositiveID(raw string) (int64, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value <= 0 {
		return 0, NewBizError(CodeSupport001, "缺少或非法身份上下文")
	}
	return value, nil
}
