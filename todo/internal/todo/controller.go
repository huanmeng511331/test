package todo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"log/slog"
	"mime"
	"net/http"
)

// CreateSwitch 功能级写入开关，用于应急快速失败。
type CreateSwitch interface {
	Enabled(ctx context.Context) bool
}

// StaticSwitch 固定取值的开关实现。
type StaticSwitch bool

// Enabled 返回开关状态。
func (s StaticSwitch) Enabled(_ context.Context) bool {
	return bool(s)
}

// TodoController 待办事项 HTTP 控制器。
type TodoController struct {
	service TodoService
	logger  *slog.Logger
	sw      CreateSwitch
}

// NewTodoController 创建待办事项 HTTP 控制器。
func NewTodoController(service TodoService, logger *slog.Logger, sw CreateSwitch) *TodoController {
	if logger == nil {
		logger = slog.Default()
	}
	if sw == nil {
		sw = StaticSwitch(true)
	}
	return &TodoController{service: service, logger: logger, sw: sw}
}

// Register 注册待办相关路由。
func (c *TodoController) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/todo/create", c.handleCreate)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func (c *TodoController) handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeResponse(w, http.StatusMethodNotAllowed, Response{Code: CodeInvalidRequest, Msg: msgMethodNotAllowed})
		return
	}
	if c.sw != nil && !c.sw.Enabled(r.Context()) {
		writeResponse(w, http.StatusServiceUnavailable, Response{Code: CodeServiceUnavailable, Msg: msgServiceUnavailable})
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeResponse(w, http.StatusBadRequest, Response{Code: CodeInvalidRequest, Msg: msgInvalidRequest})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		c.logger.Warn("read request body failed", "requestId", r.Header.Get("X-Request-Id"), "error", err)
		writeResponse(w, http.StatusBadRequest, Response{Code: CodeInvalidRequest, Msg: msgInvalidRequest})
		return
	}
	var req CreateTodoRequest
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&req); err != nil {
		c.logger.Warn("decode request body failed", "requestId", r.Header.Get("X-Request-Id"), "error", err)
		writeResponse(w, http.StatusBadRequest, Response{Code: CodeInvalidRequest, Msg: msgInvalidRequest})
		return
	}
	ctx := r.Context()
	identity, err := IdentityFromHeaders(r.Header)
	if err != nil {
		writeResponse(w, http.StatusUnauthorized, Response{Code: CodeIdentityMissing, Msg: msgIdentityMissing})
		return
	}
	ctx = WithIdentity(ctx, identity)

	result, err := c.service.CreateTodo(ctx, req)
	if err != nil {
		c.writeError(w, r, err)
		return
	}
	data := CreateTodoData{
		ID:          result.ID,
		Title:       html.EscapeString(result.Title),
		Description: html.EscapeString(result.Description),
		Status:      result.Status,
		GmtCreate:   result.GmtCreate.Format(TimeLayout),
	}
	writeResponse(w, http.StatusOK, Response{Code: CodeOK, Msg: MsgSuccess, Data: data})
}

func (c *TodoController) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		c.logger.Warn("create todo rejected", "requestId", r.Header.Get("X-Request-Id"), "code", appErr.Code)
		writeResponse(w, appErr.HTTPStatus, Response{Code: appErr.Code, Msg: appErr.Msg})
		return
	}
	c.logger.Error("create todo failed", "requestId", r.Header.Get("X-Request-Id"), "error", err)
	writeResponse(w, http.StatusInternalServerError, Response{Code: CodeInternalError, Msg: msgInternalError})
}

func writeResponse(w http.ResponseWriter, status int, response Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Default().Warn("write response failed", "error", err)
	}
}
