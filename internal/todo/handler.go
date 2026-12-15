package todo

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// RouteCreateTodo W01 接口路径，见系分 4.1。
const RouteCreateTodo = "/api/todo/create"

// MaxRequestBodyBytes 请求体最大字节数，见前后端规约 3.2。
const MaxRequestBodyBytes = 1 << 20

// NewHTTPHandler 注册 W01 HTTP 路由，租户信息由全局登录态拦截器写入上下文。
func NewHTTPHandler(controller *TodoController) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(RouteCreateTodo, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeJSON(w, http.StatusMethodNotAllowed, APIResponse{Code: RespCodeInvalidParam, Msg: "请求方法不支持"})
			return
		}
		ctx := r.Context()
		if traceID := r.Header.Get("X-Trace-Id"); traceID != "" {
			ctx = WithTraceID(ctx, traceID)
		} else {
			ctx = WithTraceID(ctx, newTraceID())
		}
		req, ok := decodeCreateRequest(w, r)
		if !ok {
			writeJSON(w, http.StatusOK, ParamError("参数错误"))
			return
		}
		tenant, _ := TenantFromContext(ctx)
		resp := controller.Create(ctx, tenant, req)
		writeJSON(w, http.StatusOK, resp)
	})
	return mux
}

// decodeCreateRequest 解析 JSON 请求体；请求体为空或解析失败返回 false。
func decodeCreateRequest(w http.ResponseWriter, r *http.Request) (CreateTodoRequest, bool) {
	var req CreateTodoRequest
	r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		return CreateTodoRequest{}, false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return CreateTodoRequest{}, false
	}
	return req, true
}

func writeJSON(w http.ResponseWriter, status int, body APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
