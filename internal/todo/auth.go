package todo

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"
)

// creatorIDHeader 网关透传的登录用户标识头（系分 A02/R03：登录态由内部网关/统一拦截器校验并透传，本系统不自建账户体系）。
const creatorIDHeader = "X-User-Id"

// creatorIDContextKey 登录用户标识的 context 键类型（避免字符串键冲突）。
type creatorIDContextKey struct{}

// RequireLogin 统一登录拦截中间件（系分 6.4.2.3：/api/** 全路径校验登录态，未登录返回 401/TODO_003）。
// 校验通过后将登录用户标识注入请求 context（R03），供 Handler 组装 creator_id。
func RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		creatorID := strings.TrimSpace(r.Header.Get(creatorIDHeader))
		// 空白视为登录态缺失；长度超过 creator_id varchar(64) 视为网关透传异常，均拒绝。
		if creatorID == "" || utf8.RuneCountInString(creatorID) > creatorIDMaxLength {
			writeJSON(w, http.StatusUnauthorized, CodeUnauthorized, msgUnauthorized, nil)
			return
		}
		ctx := context.WithValue(r.Context(), creatorIDContextKey{}, creatorID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// creatorIDFromContext 从请求 context 读取登录用户标识。
func creatorIDFromContext(ctx context.Context) (string, bool) {
	creatorID, ok := ctx.Value(creatorIDContextKey{}).(string)
	return creatorID, ok
}
