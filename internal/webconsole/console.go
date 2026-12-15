// Package webconsole 提供内部 Web 控制台的“新增待办”表单页（系分交互层）。
// 页面通过 fetch 调用 oneapi 接口 POST /api/todo/item；登录态依赖内部网关注入（A02）。
package webconsole

import (
	_ "embed" // go:embed 指令所需（注入 []byte 时使用空白导入）
	"net/http"
)

//go:embed index.html
var consoleHTML []byte

// Handler 返回新增待办表单页处理器（GET /）。
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// 内部工具页面不缓存，避免开关关闭（系统维护中）等状态展示过期。
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(consoleHTML)
	})
}
