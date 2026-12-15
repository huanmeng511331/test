package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"aiwork/todo/internal/model"
	"aiwork/todo/internal/service"
)

// maxRequestBodyBytes 请求体大小上限（R07）。
const maxRequestBodyBytes = 8 * 1024

// 网关透传请求头。
const (
	headerUserID   = "X-User-Id"
	headerTenantID = "X-Tenant-Id"
)

// TodoTaskHandler 待办事项 HTTP 处理器。
type TodoTaskHandler struct {
	svc     service.TodoTaskService
	enabled bool
	logger  *slog.Logger
}

// NewTodoTaskHandler 构造待办事项 HTTP 处理器。
func NewTodoTaskHandler(svc service.TodoTaskService, enabled bool, logger *slog.Logger) *TodoTaskHandler {
	return &TodoTaskHandler{svc: svc, enabled: enabled, logger: logger}
}

type createTaskRequest struct {
	TaskTitle string `json:"taskTitle"`
	TaskDesc  string `json:"taskDesc"`
	RequestID string `json:"requestId"`
}

type createTaskData struct {
	TaskID int64 `json:"taskId"`
}

type apiResponse struct {
	Result string          `json:"result"`
	Msg    string          `json:"msg"`
	Data   json.RawMessage `json:"data,omitempty"`
}

// CreateTask 处理 POST /api/todo/task/create。
func (h *TodoTaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	if !h.enabled {
		writeError(w, model.ResultTodo005, "系统内部错误")
		return
	}
	identity, ok := parseIdentity(r)
	if !ok {
		writeError(w, model.ResultTodo004, "未获取到登录用户身份")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes+1))
	if err != nil || len(body) > maxRequestBodyBytes {
		writeError(w, model.ResultTodo005, "参数解析失败")
		return
	}
	req := createTaskRequest{}
	if err = json.Unmarshal(body, &req); err != nil {
		writeError(w, model.ResultTodo005, "参数解析失败")
		return
	}
	ctx = service.WithUserIdentity(ctx, identity)
	resp, err := h.svc.CreateTask(ctx, service.CreateTaskRequest{
		TaskTitle: req.TaskTitle,
		TaskDesc:  req.TaskDesc,
		RequestID: req.RequestID,
	})
	if err != nil {
		appErr := &model.AppError{}
		if errors.As(err, &appErr) {
			h.logger.Warn("create todo failed", "userId", identity.UserID, "code", appErr.Code, "error", appErr.Err)
			writeError(w, appErr.Code, appErr.Msg)
			return
		}
		h.logger.Error("create todo failed", "userId", identity.UserID, "error", err)
		writeError(w, model.ResultTodo005, "系统内部错误")
		return
	}
	h.logger.Info("create todo succeeded", "userId", identity.UserID, "taskId", resp.TaskID)
	writeOK(w, createTaskData{TaskID: resp.TaskID})
}

func parseIdentity(r *http.Request) (service.UserIdentity, bool) {
	userID, err := strconv.ParseInt(strings.TrimSpace(r.Header.Get(headerUserID)), 10, 64)
	if err != nil || userID <= 0 {
		return service.UserIdentity{}, false
	}
	tenantID := model.DefaultTenantID
	if raw := strings.TrimSpace(r.Header.Get(headerTenantID)); raw != "" {
		parsed, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || parsed < 0 {
			return service.UserIdentity{}, false
		}
		tenantID = parsed
	}
	return service.UserIdentity{TenantID: tenantID, UserID: userID}, true
}

func writeOK(w http.ResponseWriter, data any) {
	raw, err := json.Marshal(data)
	if err != nil {
		writeError(w, model.ResultTodo005, "系统内部错误")
		return
	}
	writeResponse(w, apiResponse{Result: model.ResultOK, Msg: "SUCCESS", Data: raw})
}

func writeError(w http.ResponseWriter, code, msg string) {
	writeResponse(w, apiResponse{Result: code, Msg: msg})
}

func writeMethodNotAllowed(w http.ResponseWriter) {
	w.Header().Set("Allow", http.MethodPost)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusMethodNotAllowed)
	if err := json.NewEncoder(w).Encode(apiResponse{Result: model.ResultTodo005, Msg: "请求方法不支持"}); err != nil {
		// 响应已写出，仅保留契约，不中断主流程。
		return
	}
}

func writeResponse(w http.ResponseWriter, payload apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// 响应已写出，无法再修改状态码。
		return
	}
}
