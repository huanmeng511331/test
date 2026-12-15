package todo

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"todo-service/internal/common"
)

const maxRequestBodyBytes = 64 * 1024

// Envelope is the unified oneapi response body {code, msg, data}.
type Envelope struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// TodoController exposes the todo HTTP endpoints.
type TodoController struct {
	svc    *TodoService
	logger *slog.Logger
}

// NewTodoController builds the controller.
func NewTodoController(svc *TodoService) *TodoController {
	return &TodoController{svc: svc, logger: slog.Default()}
}

// Register mounts the todo routes on mux.
func (c *TodoController) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/todo/create", c.handleCreate)
}

func (c *TodoController) handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeEnvelope(w, NewTodoError(CodeParamInvalid, "请求参数格式错误"), nil)
		return
	}

	if _, ok := common.UserFromContext(r.Context()); !ok {
		writeEnvelope(w, NewTodoError(CodeUnauthorized, "未登录或登录态失效"), nil)
		return
	}

	req, err := decodeCreateRequest(w, r)
	if err != nil {
		writeEnvelope(w, WrapTodoError(CodeParamInvalid, "请求参数格式错误", err), nil)
		return
	}

	resp, err := c.svc.CreateTodo(r.Context(), req)
	if err != nil {
		writeEnvelope(w, err, nil)
		return
	}
	writeEnvelope(w, nil, resp)
}

// decodeCreateRequest binds the JSON body. Empty body is treated as an empty
// request so that title validation returns TODO_001.
func decodeCreateRequest(w http.ResponseWriter, r *http.Request) (CreateTodoRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	var req CreateTodoRequest
	if err := decoder.Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			return CreateTodoRequest{}, nil
		}
		return CreateTodoRequest{}, err
	}
	return req, nil
}

func writeEnvelope(w http.ResponseWriter, bizErr error, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if bizErr != nil {
		todoErr, ok := AsTodoError(bizErr)
		if !ok {
			todoErr = NewTodoError(CodeCreateFailed, "创建失败，请稍后重试")
			slog.Error("unexpected todo error", "error", bizErr)
		}
		w.WriteHeader(httpStatusFor(todoErr.Code))
		_ = json.NewEncoder(w).Encode(Envelope{Code: todoErr.Code, Msg: todoErr.Message})
		return
	}
	w.WriteHeader(httpStatusFor(CodeOK))
	_ = json.NewEncoder(w).Encode(Envelope{Code: CodeOK, Msg: CodeMsgOK, Data: data})
}
