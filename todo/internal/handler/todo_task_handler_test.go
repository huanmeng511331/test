package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aiwork/todo/internal/model"
	"aiwork/todo/internal/service"
)

type stubService struct {
	resp service.CreateTaskResponse
	err  error
	req  service.CreateTaskRequest
	uid  int64
}

func (s *stubService) CreateTask(ctx context.Context, req service.CreateTaskRequest) (service.CreateTaskResponse, error) {
	s.req = req
	identity, _ := service.UserIdentityFromContext(ctx)
	s.uid = identity.UserID
	return s.resp, s.err
}

func TestCreateTaskHandler_Success(t *testing.T) {
	svc := &stubService{resp: service.CreateTaskResponse{TaskID: 10001}}
	h := NewTodoTaskHandler(svc, true, testLogger())
	r := httptest.NewRequest(http.MethodPost, "/api/todo/task/create", strings.NewReader(`{"taskTitle":"提交季度总结","taskDesc":"Q4","requestId":"req-1"}`))
	r.Header.Set("X-User-Id", "42")
	w := httptest.NewRecorder()

	h.CreateTask(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var body struct {
		Result string `json:"result"`
		Data   struct {
			TaskID int64 `json:"taskId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid body: %v", err)
	}
	if body.Result != model.ResultOK || body.Data.TaskID != 10001 {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
	if svc.uid != 42 || svc.req.RequestID != "req-1" {
		t.Fatalf("unexpected forwarding: uid=%d req=%+v", svc.uid, svc.req)
	}
}

func TestCreateTaskHandler_NoUser(t *testing.T) {
	svc := &stubService{}
	h := NewTodoTaskHandler(svc, true, testLogger())
	r := httptest.NewRequest(http.MethodPost, "/api/todo/task/create", strings.NewReader(`{"taskTitle":"a","requestId":"req-1"}`))
	w := httptest.NewRecorder()

	h.CreateTask(w, r)

	if !strings.Contains(w.Body.String(), model.ResultTodo004) {
		t.Fatalf("expected TODO_004, got %s", w.Body.String())
	}
}

func TestCreateTaskHandler_InvalidJSON(t *testing.T) {
	svc := &stubService{}
	h := NewTodoTaskHandler(svc, true, testLogger())
	r := httptest.NewRequest(http.MethodPost, "/api/todo/task/create", strings.NewReader(`{bad`))
	r.Header.Set("X-User-Id", "42")
	w := httptest.NewRecorder()

	h.CreateTask(w, r)

	if !strings.Contains(w.Body.String(), model.ResultTodo005) {
		t.Fatalf("expected TODO_005, got %s", w.Body.String())
	}
}

func TestCreateTaskHandler_FeatureDisabled(t *testing.T) {
	svc := &stubService{}
	h := NewTodoTaskHandler(svc, false, testLogger())
	r := httptest.NewRequest(http.MethodPost, "/api/todo/task/create", strings.NewReader(`{"taskTitle":"a","requestId":"req-1"}`))
	r.Header.Set("X-User-Id", "42")
	w := httptest.NewRecorder()

	h.CreateTask(w, r)

	if !strings.Contains(w.Body.String(), model.ResultTodo005) {
		t.Fatalf("expected TODO_005, got %s", w.Body.String())
	}
}

func TestCreateTaskHandler_MethodNotAllowed(t *testing.T) {
	svc := &stubService{}
	h := NewTodoTaskHandler(svc, true, testLogger())
	r := httptest.NewRequest(http.MethodGet, "/api/todo/task/create", nil)
	r.Header.Set("X-User-Id", "42")
	w := httptest.NewRecorder()

	h.CreateTask(w, r)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", w.Code)
	}
	if svc.req.RequestID != "" {
		t.Fatalf("expected service not to be called on GET, got %+v", svc.req)
	}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
