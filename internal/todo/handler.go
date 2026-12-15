package todo

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"
)

const (
	// maxCreateBodyBytes 新增接口请求体大小上限（1MB）。
	maxCreateBodyBytes  = 1 << 20
	msgMethodNotAllowed = "请求方法不支持"
	msgInvalidBody      = "请求体格式错误"
	msgTodoNotFound     = "待办事项不存在或无权访问"
)

// createTodoBody 新增待办请求体。
type createTodoBody struct {
	ItemName string  `json:"itemName"`
	ItemDesc *string `json:"itemDesc"`
}

// TodoHandler HTTP 交互层。
type TodoHandler struct {
	service TodoService
}

// NewTodoHandler 构造处理器。
func NewTodoHandler(service TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

// RegisterRoutes 注册 oneapi 路由。
func (h *TodoHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/todo/create", h.handleCreate)
	mux.HandleFunc("/api/todo/get", h.handleGet)
}

func (h *TodoHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if r.Method != http.MethodPost {
		writeErr(w, r, http.StatusMethodNotAllowed, NewBizError(CodeSupport001, msgMethodNotAllowed))
		return
	}
	identity, err := ParseIdentity(r.Header)
	if err != nil {
		writeErr(w, r, http.StatusOK, err)
		return
	}
	var body createTodoBody
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCreateBodyBytes))
	if err := decoder.Decode(&body); err != nil {
		writeErr(w, r, http.StatusBadRequest, NewBizError(CodeSupport001, msgInvalidBody))
		return
	}
	resp, err := h.service.CreateTodo(r.Context(), identity, CreateTodoRequest{
		ItemName: body.ItemName,
		ItemDesc: body.ItemDesc,
	})
	if err != nil {
		writeErr(w, r, http.StatusOK, err)
		return
	}
	logAccess(r, CodeOK, time.Since(start), identity.TenantID)
	writeJSON(w, http.StatusOK, Result{Code: CodeOK, Msg: MsgSuccess, Data: resp})
}

func (h *TodoHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if r.Method != http.MethodGet {
		writeErr(w, r, http.StatusMethodNotAllowed, NewBizError(CodeSupport001, msgMethodNotAllowed))
		return
	}
	identity, err := ParseIdentity(r.Header)
	if err != nil {
		writeErr(w, r, http.StatusOK, err)
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, r, http.StatusOK, NewBizError(CodeTodo003, msgTodoNotFound))
		return
	}
	resp, err := h.service.GetTodo(r.Context(), identity, GetTodoRequest{ID: id})
	if err != nil {
		writeErr(w, r, http.StatusOK, err)
		return
	}
	logAccess(r, CodeOK, time.Since(start), identity.TenantID)
	writeJSON(w, http.StatusOK, Result{Code: CodeOK, Msg: MsgSuccess, Data: resp})
}

func writeErr(w http.ResponseWriter, r *http.Request, status int, err error) {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		if bizErr.Cause != nil {
			log.Printf("path=%s code=%s msg=%s cause=%v", r.URL.Path, bizErr.Code, bizErr.Msg, bizErr.Cause)
		} else {
			log.Printf("path=%s code=%s msg=%s", r.URL.Path, bizErr.Code, bizErr.Msg)
		}
		writeJSON(w, status, Result{Code: bizErr.Code, Msg: bizErr.Msg})
		return
	}
	log.Printf("path=%s code=%s err=%v", r.URL.Path, CodeTodo004, err)
	writeJSON(w, http.StatusInternalServerError, Result{Code: CodeTodo004, Msg: "服务内部错误"})
}

func logAccess(r *http.Request, code string, cost time.Duration, tenantID int64) {
	log.Printf("path=%s code=%s cost_ms=%d tenant_id=%d", r.URL.Path, code, cost.Milliseconds(), tenantID)
}

func writeJSON(w http.ResponseWriter, status int, body Result) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response failed: %v", err)
	}
}
