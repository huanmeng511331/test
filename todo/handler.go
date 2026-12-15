package todo

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

// 最小请求体限制，防止超大请求体进入业务逻辑。
const maxBodyBytes = 64 * 1024

// Response 通用响应结构：{code, msg, data}，对应系分 5.1.1.2。
type Response struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// TodoHandler 新增待办 HTTP 处理器，对应 W01。
type TodoHandler struct {
	service *TodoService
	log     *slog.Logger
	enabled func() bool
	getUser func(r *http.Request) UserContext
}

// NewTodoHandler 创建处理器。enabled 为功能开关 todo.create.enabled（系分 7.3），可为 nil 表示默认开启。
func NewTodoHandler(service *TodoService, logger *slog.Logger, enabled func() bool, getUser func(r *http.Request) UserContext) *TodoHandler {
	if logger == nil {
		logger = slog.Default()
	}
	if enabled == nil {
		enabled = func() bool { return true }
	}
	if getUser == nil {
		getUser = FromRequest
	}
	return &TodoHandler{service: service, log: logger, enabled: enabled, getUser: getUser}
}

// RegisterRoutes 注册路由 POST /api/todo/create。
func (h *TodoHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/todo/create", h.handleCreate)
}

// handleCreate 处理 W01 新增待办事项。
func (h *TodoHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, Response{Code: CodeInvalidReqID, Msg: "method not allowed"})
		return
	}
	if !h.enabled() {
		writeJSON(w, http.StatusServiceUnavailable, Response{Code: CodeFeatureDisabled, Msg: "待办新增功能已关闭"})
		return
	}
	userCtx := h.getUser(r)
	if strings.TrimSpace(userCtx.UserID) == "" {
		writeBizError(w, NewBizError(CodeNoLoginUser, "未获取到登录用户信息", nil), h.log)
		return
	}
	if userCtx.TenantID == "" {
		userCtx.TenantID = DefaultTenantID
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req CreateTodoRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeBizError(w, NewBizError(CodeDescTooLong, "请求体超出大小限制", err), h.log)
			return
		}
		writeBizError(w, NewBizError(CodeInvalidReqID, "请求体格式非法", err), h.log)
		return
	}

	dto, err := h.service.CreateTodo(r.Context(), req, userCtx)
	if err != nil {
		writeBizError(w, err, h.log)
		return
	}
	writeJSON(w, http.StatusOK, Response{Code: CodeOK, Msg: "SUCCESS", Data: dto})
}

// FromRequest 从网关透传的请求头解析登录态；生产环境应替换为统一登录态拦截器解析结果。
func FromRequest(r *http.Request) UserContext {
	return UserContext{
		UserID:   r.Header.Get("X-User-Id"),
		TenantID: r.Header.Get("X-Tenant-Id"),
	}
}

func writeBizError(w http.ResponseWriter, err error, logger *slog.Logger) {
	if bizErr, ok := AsBizError(err); ok {
		status := http.StatusBadRequest
		switch bizErr.Code {
		case CodeNoLoginUser:
			status = http.StatusUnauthorized
		case CodeWriteFailed:
			status = http.StatusInternalServerError
		}
		if status >= http.StatusInternalServerError {
			logger.Error("todo.request_failed", "code", bizErr.Code, "msg", bizErr.Message, "err", bizErr.Cause)
		} else {
			logger.Warn("todo.request_rejected", "code", bizErr.Code, "msg", bizErr.Message)
		}
		writeJSON(w, status, Response{Code: bizErr.Code, Msg: bizErr.Message})
		return
	}
	logger.Error("todo.request_unknown_error", "err", err)
	writeJSON(w, http.StatusInternalServerError, Response{Code: CodeWriteFailed, Msg: "待办写入失败，请稍后重试"})
}

func writeJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}
