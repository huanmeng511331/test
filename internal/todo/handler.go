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
	featureGate   FeatureGate
	logger        *slog.Logger
}

// NewHandler 创建待办事项 HTTP 处理器。
func NewHandler(service Service, authenticator Authenticator) *Handler {
	return NewHandlerWithGate(service, authenticator, NewFeatureGate(true, nil))
}

// NewHandlerWithGate 创建带灰度/应急开关的待办事项 HTTP 处理器。
func NewHandlerWithGate(service Service, authenticator Authenticator, featureGate FeatureGate) *Handler {
	if featureGate == nil {
		featureGate = NewFeatureGate(true, nil)
	}
	return &Handler{
		service:       service,
		authenticator: authenticator,
		featureGate:   featureGate,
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

// createTodoData 新增待办事项成功出参数据。
type createTodoData struct {
	ID int64 `json:"id"`
}

// ServeHTTP 处理 POST /api/todo/create。
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeResponse(w, http.StatusMethodNotAllowed, apiResponse{
			Result: CodeMethodNotAllowed,
			Msg:    errorMessages[CodeMethodNotAllowed],
		})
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
	if h.featureGate != nil && !h.featureGate.Allowed(auth) {
		h.logger.Warn("create todo rejected: feature disabled", "code", CodeFeatureDisabled, "tenantId", auth.TenantID)
		writeResponse(w, http.StatusOK, apiResponse{Result: CodeFeatureDisabled, Msg: errorMessages[CodeFeatureDisabled]})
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
		Data:   createTodoData{ID: resp.ID},
	})
}

// writeResponse 输出 JSON 响应。
func writeResponse(w http.ResponseWriter, status int, resp apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Default().Error("write todo response failed", "error", err)
	}
}
