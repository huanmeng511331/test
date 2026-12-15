// Package controller 提供待办模块的 HTTP 入口。
package controller

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"todo-service/internal/todo/errcode"
	"todo-service/internal/todo/model"
	"todo-service/internal/todo/service"
)

const (
	createTodoPath      = "/api/todo/create"
	headerUserID        = "X-User-Id"
	headerTenantID      = "X-Tenant-Id"
	headerTraceID       = "X-Trace-Id"
	maxRequestBodyLen   = 1 << 20
	msgSuccess          = "SUCCESS"
	msgDisabled         = "功能暂不可用，请稍后重试"
	messageTrailingData = "请求体格式非法"
)

// TodoController 待办 HTTP 控制器。
type TodoController struct {
	svc           service.TodoService
	logger        *slog.Logger
	createEnabled bool
	successCount  atomic.Int64
	failCount     atomic.Int64
}

// NewTodoController 创建待办控制器。
func NewTodoController(svc service.TodoService, logger *slog.Logger) *TodoController {
	if logger == nil {
		logger = slog.Default()
	}
	return &TodoController{svc: svc, logger: logger, createEnabled: true}
}

// SetCreateEnabled 设置创建接口应急开关。
func (c *TodoController) SetCreateEnabled(enabled bool) {
	c.createEnabled = enabled
}

// CreateMetrics 返回创建接口进程内累计成功/失败次数。
func (c *TodoController) CreateMetrics() (success int64, fail int64) {
	return c.successCount.Load(), c.failCount.Load()
}

// RegisterRoutes 注册待办接口路由。
func (c *TodoController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc(createTodoPath, c.handleCreateTodo)
}

// handleCreateTodo 处理 POST /api/todo/create。
func (c *TodoController) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	traceID := strings.TrimSpace(r.Header.Get(headerTraceID))
	if traceID == "" {
		traceID = strconv.FormatInt(start.UnixNano(), 10)
	}
	var (
		tenantID int64
		userID   string
		result   = errcode.TODO_006
	)
	defer func() {
		if result == errcode.OK {
			c.successCount.Add(1)
		} else {
			c.failCount.Add(1)
		}
		c.logger.Info("create todo request finished",
			"traceId", traceID,
			"tenantId", tenantID,
			"userId", userID,
			"resultCode", result,
			"costMs", time.Since(start).Milliseconds(),
		)
	}()

	if r.Method != http.MethodPost {
		writeError(w, errcode.ErrInvalidParam("请求方法不支持"))
		return
	}

	if !c.createEnabled {
		writeError(w, errcode.New(errcode.TODO_006, msgDisabled, http.StatusServiceUnavailable))
		return
	}

	var authErr *errcode.BizError
	userID, tenantID, authErr = parseIdentity(r)
	if authErr != nil {
		result = authErr.Code
		writeError(w, authErr)
		return
	}

	req, parseErr := decodeCreateRequest(r.Body)
	if parseErr != nil {
		result = parseErr.Code
		writeError(w, parseErr)
		return
	}
	req.TenantID = tenantID
	req.UserID = userID

	resp, err := c.svc.CreateTodo(r.Context(), req)
	if err != nil {
		var bizErr *errcode.BizError
		if errors.As(err, &bizErr) {
			result = bizErr.Code
			writeError(w, bizErr)
			return
		}
		c.logger.Error("create todo failed", "tenantId", tenantID, "userId", userID, "err", err)
		writeError(w, errcode.ErrSystemBusy())
		return
	}
	result = errcode.OK
	writeJSON(w, http.StatusOK, model.APIResponse{Code: errcode.OK, Msg: msgSuccess, Data: resp})
}

// parseIdentity 从登录态注入的请求头中解析用户与租户身份。
func parseIdentity(r *http.Request) (string, int64, *errcode.BizError) {
	userID := strings.TrimSpace(r.Header.Get(headerUserID))
	tenantRaw := strings.TrimSpace(r.Header.Get(headerTenantID))
	if userID == "" || tenantRaw == "" {
		return "", 0, errcode.ErrUnauthorized()
	}
	tenantID, err := strconv.ParseInt(tenantRaw, 10, 64)
	if err != nil || tenantID <= 0 {
		return "", 0, errcode.ErrUnauthorized()
	}
	return userID, tenantID, nil
}

// decodeCreateRequest 解析请求体，屏蔽入参中的身份字段。
func decodeCreateRequest(body io.Reader) (model.CreateTodoRequest, *errcode.BizError) {
	var req model.CreateTodoRequest
	decoder := json.NewDecoder(io.LimitReader(body, maxRequestBodyLen))
	if err := decoder.Decode(&req); err != nil {
		return req, errcode.ErrInvalidParam("请求体格式非法")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return req, errcode.ErrInvalidParam(messageTrailingData)
	}
	return req, nil
}

// writeError 输出业务错误响应。
func writeError(w http.ResponseWriter, bizErr *errcode.BizError) {
	writeJSON(w, bizErr.HTTPStatus, model.APIResponse{Code: bizErr.Code, Msg: bizErr.Msg})
}

// writeJSON 输出 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, payload model.APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
