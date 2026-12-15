package todo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type stubService struct {
	result CreateTodoResult
	err    error
	req    CreateTodoRequest
	ctx    context.Context
}

func (s *stubService) CreateTodo(ctx context.Context, req CreateTodoRequest) (CreateTodoResult, error) {
	s.ctx = ctx
	s.req = req
	return s.result, s.err
}

func newTestController(svc TodoService, enabled bool) *TodoController {
	return NewTodoController(svc, slog.New(slog.NewTextHandler(io.Discard, nil)), StaticSwitch(enabled))
}

func postCreate(c *TodoController, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	c.handleCreate(rec, req)
	return rec
}

func TestHandleCreateSuccess(t *testing.T) {
	svc := &stubService{result: CreateTodoResult{
		ID:          10001,
		Title:       "<b>周报</b>",
		Description: "a & b",
		Status:      StatusPending,
		GmtCreate:   time.Date(2026, 12, 15, 10, 20, 30, 0, time.UTC),
	}}
	c := newTestController(svc, true)
	rec := postCreate(c, `{"title":"周报","description":"x","requestId":"r1"}`, map[string]string{
		HeaderCreatorID: "u-1",
		HeaderTenantID:  "9",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp struct {
		Code string         `json:"code"`
		Msg  string         `json:"msg"`
		Data CreateTodoData `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Code != CodeOK || resp.Data.ID != 10001 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Data.Title != "&lt;b&gt;周报&lt;/b&gt;" || resp.Data.Description != "a &amp; b" {
		t.Fatalf("expected html escaping, got %+v", resp.Data)
	}
	if resp.Data.GmtCreate != "2026-12-15 10:20:30" {
		t.Fatalf("unexpected time format: %s", resp.Data.GmtCreate)
	}
	identity, err := ContextIdentityProvider{}.GetIdentity(svc.ctx)
	if err != nil || identity.TenantID != 9 || identity.CreatorID != "u-1" {
		t.Fatalf("identity not propagated: %+v %v", identity, err)
	}
}

func TestHandleCreateInvalidContentType(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	newTestController(&stubService{}, true).handleCreate(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandleCreateInvalidJSON(t *testing.T) {
	rec := postCreate(newTestController(&stubService{}, true), `{"title":`, map[string]string{HeaderCreatorID: "u-1"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), CodeInvalidRequest) {
		t.Fatalf("expected TODO_004, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestHandleCreateIdentityMissing(t *testing.T) {
	rec := postCreate(newTestController(&stubService{}, true), `{"title":"x"}`, nil)
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), CodeIdentityMissing) {
		t.Fatalf("expected 401 TODO_006, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestHandleCreateServiceRejected(t *testing.T) {
	svc := &stubService{err: ErrTitleEmpty()}
	rec := postCreate(newTestController(svc, true), `{"title":""}`, map[string]string{HeaderCreatorID: "u-1"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), CodeTitleEmpty) {
		t.Fatalf("expected 400 TODO_001, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestHandleCreateServiceInternalError(t *testing.T) {
	svc := &stubService{err: errors.New("db failure")}
	rec := postCreate(newTestController(svc, true), `{"title":"x"}`, map[string]string{HeaderCreatorID: "u-1"})
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), CodeInternalError) {
		t.Fatalf("expected 500 TODO_500, got %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "db failure") {
		t.Fatalf("internal error detail leaked")
	}
}

func TestHandleCreateMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/todo/create", nil)
	rec := httptest.NewRecorder()
	newTestController(&stubService{}, true).handleCreate(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestHandleCreateSwitchDisabled(t *testing.T) {
	svc := &stubService{}
	rec := postCreate(newTestController(svc, false), `{"title":"x"}`, map[string]string{HeaderCreatorID: "u-1"})
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), CodeServiceUnavailable) {
		t.Fatalf("expected 503 TODO_503, got %d %s", rec.Code, rec.Body.String())
	}
	if svc.ctx != nil {
		t.Fatalf("service must not be invoked when switch is disabled")
	}
}
