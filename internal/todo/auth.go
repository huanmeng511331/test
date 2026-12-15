package todo

import "net/http"

// PermissionTodoCreate 待办创建权限点。
const PermissionTodoCreate = "todo:create"

// AuthContext 登录态上下文，由全局登录态拦截器解析得到。
type AuthContext struct {
	UserID      int64
	TenantID    int64
	Permissions []string
}

// HasPermission 判断当前登录态是否具备指定权限点。
func (a AuthContext) HasPermission(permission string) bool {
	for _, p := range a.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// Authenticator 抽象登录态解析，便于接入全局拦截器与单测替换。
type Authenticator interface {
	// Authenticate 解析请求登录态；未登录或失效返回 false。
	Authenticate(r *http.Request) (AuthContext, bool)
}
