package todo

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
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
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, Result{Code: CodeSupport001, Msg: "请求方法不支持"})
		return
	}
	identity, err := ParseIdentity(r.Header)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	var body createTodoBody
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, Result{Code: CodeSupport001, Msg: "请求体格式错误"})
		return
	}
	resp, err := h.service.CreateTodo(r.Context(), identity, CreateTodoRequest{
		ItemName: body.ItemName,
		ItemDesc: body.ItemDesc,
	})
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, Result{Code: CodeOK, Msg: MsgSuccess, Data: resp})
}

func (h *TodoHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, Result{Code: CodeSupport001, Msg: "请求方法不支持"})
		return
	}
	identity, err := ParseIdentity(r.Header)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusOK, Result{Code: CodeTodo003, Msg: "待办事项不存在或无权访问"})
		return
	}
	resp, err := h.service.GetTodo(r.Context(), identity, GetTodoRequest{ID: id})
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, Result{Code: CodeOK, Msg: MsgSuccess, Data: resp})
}

func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		log.Printf("path=%s code=%s msg=%s", r.URL.Path, bizErr.Code, bizErr.Msg)
		writeJSON(w, http.StatusOK, Result{Code: bizErr.Code, Msg: bizErr.Msg})
		return
	}
	log.Printf("path=%s code=%s err=%v", r.URL.Path, CodeTodo004, err)
	writeJSON(w, http.StatusInternalServerError, Result{Code: CodeTodo004, Msg: "服务内部错误"})
}

func writeJSON(w http.ResponseWriter, status int, body Result) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response failed: %v", err)
	}
}
