package handler

import (
	"crypto/subtle"
	"log/slog"
	"net/http"

	"aiwork/todo/internal/model"
)

// headerGatewayToken 网关注入的内部共享令牌请求头，用于识别请求确实来自可信网关。
const headerGatewayToken = "X-Gateway-Token"

// RequireGateway 校验请求来自可信网关并具备登录身份（S8.1）。
// gatewayToken 非空时强制校验请求头 X-Gateway-Token；为空时仅依赖部署层网络隔离，
// 此时记录告警日志提示需在网关侧剥离客户端自带的 X-User-Id / X-Tenant-Id（S8.1）。
func RequireGateway(gatewayToken string, logger *slog.Logger, next http.Handler) http.Handler {
	if gatewayToken == "" && logger != nil {
		logger.Warn("gateway token not configured, relying on network isolation for identity headers")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if gatewayToken != "" {
			got := r.Header.Get(headerGatewayToken)
			if subtle.ConstantTimeCompare([]byte(got), []byte(gatewayToken)) != 1 {
				writeError(w, model.ResultTodo004, "未获取到登录用户身份")
				return
			}
		}
		if _, ok := parseIdentity(r); !ok {
			writeError(w, model.ResultTodo004, "未获取到登录用户身份")
			return
		}
		next.ServeHTTP(w, r)
	})
}
