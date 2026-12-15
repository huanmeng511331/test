package todo

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

const (
	// successMessage 成功响应提示信息。
	successMessage      = "SUCCESS"
	maxRequestBodyBytes = 16 * 1024
)

// Handler 待办事项 HTTP 处理器（W01: POST /api/todo/create）。
type Handler struct {
	service       Service
	authenticator Authenticator
	logger        *slog.Logger
}

// NewHandler 创建待办事项 HTTP 处理器。
func NewHandler(service Service, authenticator Authenticator) *Handler {
	return &Handler{
		service:       service,
		authenticator: authenticator,
		logger:        slog.Default(),
	}
}

// createTodoRequest 接口入参，仅暴露 title/description；tenant_id/user_id 不接受客户端传入。
type createTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// apiResponse 统一出参结构。
type apiResponse struct {
	Result string      `json:"result"`
	Msg    string      `json:"msg"`
	Data   interface{} `json:"data,omitempty"`
}

// ServeHTTP 处理 POST /api/todo/create。
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	auth, ok := h.authenticator.Authenticate(r)
	if !ok {
		writeResponse(w, http.StatusOK, apiResponse{Result: CodeUnauthenticated, Msg: errorMessages[CodeUnauthenticated]})
		return
	}
	if !auth.HasPermission(PermissionTodoCreate) {
		writeResponse(w, http.StatusOK, apiResponse{Result: CodeNoPermission, Msg: errorMessages[CodeNoPermission]})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req createTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("create todo rejected: decode request body failed", "code", CodeTitleEmpty, "error", err)
		writeResponse(w, http.StatusOK, apiResponse{Result: CodeTitleEmpty, Msg: errorMessages[CodeTitleEmpty]})
		return
	}

	operator := Operator{TenantID: auth.TenantID, UserID: auth.UserID}
	resp, err := h.service.CreateTodo(r.Context(), CreateTodoRequest{
		Title:       req.Title,
		Description: req.Description,
		Operator:    operator,
	})
	if err != nil {
		var bizErr *BizError
		if errors.As(err, &bizErr) {
			writeResponse(w, http.StatusOK, apiResponse{Result: bizErr.Code, Msg: bizErr.Message})
			return
		}
		h.logger.Error("create todo failed: unexpected error", "error", err)
		writeResponse(w, http.StatusOK, apiResponse{Result: CodeInternalError, Msg: errorMessages[CodeInternalError]})
		return
	}

	writeResponse(w, http.StatusOK, apiResponse{
		Result: ResultOK,
		Msg:    successMessage,
		Data:   map[string]interface{}{"id": resp.ID},
	})
}

// writeResponse 输出 JSON 响应。
func writeResponse(w http.ResponseWriter, status int, resp apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}
