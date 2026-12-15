package todo

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// 接口路径与请求体大小上限。
const (
	createTodoItemPath = "/api/todo/items"
	maxRequestBodySize = 1 << 20
)

// createTodoItemBody 新增待办事项请求体。
type createTodoItemBody struct {
	ItemName string `json:"itemName"`
	ItemDesc string `json:"itemDesc"`
}

// TodoItemController 待办事项控制器。
type TodoItemController struct {
	service TodoItemService
}

// NewTodoItemController 构造控制器。
func NewTodoItemController(service TodoItemService) *TodoItemController {
	return &TodoItemController{service: service}
}

// RegisterRoutes 注册 todo 模块路由。
func (c *TodoItemController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc(createTodoItemPath, c.handleCreateTodoItem)
}

// NewRouter 装配路由并挂载全局登录态拦截器。
func NewRouter(service TodoItemService) http.Handler {
	mux := http.NewServeMux()
	controller := NewTodoItemController(service)
	controller.RegisterRoutes(mux)
	return AuthInterceptor(mux)
}

func (c *TodoItemController) handleCreateTodoItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeResult(w, http.StatusMethodNotAllowed, Result{Code: CodeTodo000, Msg: MsgTodo000})
		return
	}
	var body createTodoItemBody
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBodySize))
	if err := decoder.Decode(&body); err != nil {
		writeResult(w, http.StatusBadRequest, Result{Code: CodeTodo000, Msg: MsgTodo000})
		return
	}
	result, err := c.service.CreateTodoItem(r.Context(), CreateTodoItemRequest{
		ItemName: body.ItemName,
		ItemDesc: body.ItemDesc,
	})
	if err != nil {
		writeBizError(w, err)
		return
	}
	writeResult(w, http.StatusOK, Result{Code: CodeOK, Msg: MsgSuccess, Data: result})
}

func writeBizError(w http.ResponseWriter, err error) {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		writeResult(w, http.StatusOK, Result{Code: bizErr.Code, Msg: bizErr.Msg})
		return
	}
	log.Printf("unexpected error: %v", err)
	writeResult(w, http.StatusInternalServerError, Result{Code: CodeTodo006, Msg: MsgTodo006})
}

func writeResult(w http.ResponseWriter, status int, result Result) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("write response failed: %v", err)
	}
}
