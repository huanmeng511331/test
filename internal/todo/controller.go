package todo

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
)

// 接口路径与请求体大小上限。
const (
	createTodoItemPath = "/api/todo/items"
	maxRequestBodySize = 1 << 20
	headerTraceID      = "X-Trace-Id"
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
	return traceMiddleware(AuthInterceptor(mux))
}

// traceMiddleware 为每个请求生成/透传 traceId，并记录耗时与结果。
func traceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get(headerTraceID)
		if traceID == "" {
			traceID = newTraceID()
		}
		w.Header().Set(headerTraceID, traceID)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(recorder, r.WithContext(WithTraceID(r.Context(), traceID)))
		log.Printf("traceId=%s method=%s path=%s status=%d costMs=%d",
			traceID, r.Method, r.URL.Path, recorder.status, time.Since(start).Milliseconds())
	})
}

func newTraceID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return hex.EncodeToString(buf)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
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
		writeBizError(w, r.Context(), err)
		return
	}
	writeResult(w, http.StatusOK, Result{Code: CodeOK, Msg: MsgSuccess, Data: result})
}

func writeBizError(w http.ResponseWriter, ctx context.Context, err error) {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		writeResult(w, http.StatusOK, Result{Code: bizErr.Code, Msg: bizErr.Msg})
		return
	}
	log.Printf("unexpected error traceId=%s err=%+v", TraceIDFromContext(ctx), err)
	writeResult(w, http.StatusInternalServerError, Result{Code: CodeTodo006, Msg: MsgTodo006})
}

func writeResult(w http.ResponseWriter, status int, result Result) {
	payload, err := json.Marshal(result)
	if err != nil {
		log.Printf("marshal response failed: %v", err)
		status = http.StatusInternalServerError
		payload = []byte(`{"code":"TODO_006","msg":"创建待办事项失败"}`)
	}
	var buf bytes.Buffer
	buf.Write(payload)
	buf.WriteByte('\n')
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("write response failed: %v", err)
	}
}
