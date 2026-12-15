package todo

import (
	"log/slog"
	"net/http"
)

// NewServer 组装路由与中间件，返回服务根 Handler（系分 2 应用集成架构）。
//
// 路由：
//   - POST /api/todo/item：新增待办事项（系分 W01，登录态校验）
//   - GET  /：新增待办表单页（交互层 Web 控制台）
//
// 中间件顺序：AccessLog（访问日志/traceId，覆盖全部请求）→ RequireLogin（仅 /api/**）→ Handler。
// Go 1.22+ 方法路由：非 POST 方法访问 W01 路径由 ServeMux 直接返回 405。
func NewServer(addItem http.HandlerFunc, console http.Handler, logger *slog.Logger) http.Handler {
	// /api/** 统一登录拦截（系分 6.4.2.3）；白名单机制预留：新增豁免路径时在此细分路由。
	api := http.NewServeMux()
	api.HandleFunc("POST /api/todo/item", addItem)

	root := http.NewServeMux()
	root.Handle("/api/", RequireLogin(api))
	root.Handle("GET /{$}", console)
	return AccessLog(logger, root)
}
