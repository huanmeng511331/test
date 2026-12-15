package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"todo-service/internal/todo/errcode"
	"todo-service/internal/todo/model"
)

type stubService struct {
	gotReq model.CreateTodoRequest
	resp   *model.CreateTodoResponse
	err    error
}

func (s *stubService) CreateTodo(ctx context.Context, req model.CreateTodoRequest) (*model.CreateTodoResponse, error) {
	s.gotReq = req
	if s.err != nil {
		return nil, s.err
	}
	return s.resp, nil
}

func doCreate(t *testing.T, svc *stubService, headers map[string]string, body string) *httptest.ResponseRecorder {
	t.Helper()
	ctrl := NewTodoController(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	mux := http.NewServeMux()
	ctrl.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", bytes.NewBufferString(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) model.APIResponse {
	t.Helper()
	var resp model.APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response failed: %v, body=%s", err, rec.Body.String())
	}
	return resp
}

func TestHandleCreateTodo(t *testing.T) {
	authHeaders := map[string]string{"X-User-Id": "u-1", "X-Tenant-Id": "100"}

	t.Run("success", func(t *testing.T) {
		svc := &stubService{resp: &model.CreateTodoResponse{ID: 10001, Title: "提交周报", Status: 0, RequestID: "req-1", GmtCreate: "2026-12-15 10:20:30"}}
		rec := doCreate(t, svc, authHeaders, `{"title":"提交周报","description":"d","requestId":"req-1","tenantId":999,"userId":"hacker"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("expect 200, got %d", rec.Code)
		}
		resp := decodeBody(t, rec)
		if resp.Code != errcode.OK {
			t.Fatalf("expect OK, got %s", resp.Code)
		}
		if svc.gotReq.TenantID != 100 || svc.gotReq.UserID != "u-1" {
			t.Fatalf("identity must come from login headers, got %+v", svc.gotReq)
		}
	})

	t.Run("missing login", func(t *testing.T) {
		svc := &stubService{}
		rec := doCreate(t, svc, map[string]string{}, `{"title":"x"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expect 401, got %d", rec.Code)
		}
		if decodeBody(t, rec).Code != errcode.TODO_001 {
			t.Fatalf("expect TODO_001")
		}
	})

	t.Run("invalid tenant header", func(t *testing.T) {
		svc := &stubService{}
		rec := doCreate(t, svc, map[string]string{"X-User-Id": "u-1", "X-Tenant-Id": "abc"}, `{"title":"x"}`)
		if decodeBody(t, rec).Code != errcode.TODO_001 {
			t.Fatalf("expect TODO_001")
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		svc := &stubService{}
		rec := doCreate(t, svc, authHeaders, `{bad json`)
		if rec.Code != http.StatusBadRequest || decodeBody(t, rec).Code != errcode.TODO_002 {
			t.Fatalf("expect 400 TODO_002, got %d", rec.Code)
		}
	})

	t.Run("trailing data", func(t *testing.T) {
		svc := &stubService{}
		rec := doCreate(t, svc, authHeaders, `{"title":"x"}{"title":"y"}`)
		if rec.Code != http.StatusBadRequest || decodeBody(t, rec).Code != errcode.TODO_002 {
			t.Fatalf("expect 400 TODO_002, got %d", rec.Code)
		}
	})

	t.Run("switch disabled", func(t *testing.T) {
		ctrl := NewTodoController(&stubService{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		ctrl.SetCreateEnabled(false)
		mux := http.NewServeMux()
		ctrl.RegisterRoutes(mux)
		req := httptest.NewRequest(http.MethodPost, "/api/todo/create", bytes.NewBufferString(`{"title":"x"}`))
		for k, v := range authHeaders {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable || decodeBody(t, rec).Code != errcode.TODO_006 {
			t.Fatalf("expect 503 TODO_006, got %d", rec.Code)
		}
	})

	t.Run("biz error pass through", func(t *testing.T) {
		svc := &stubService{err: errcode.ErrTitleTooLong()}
		rec := doCreate(t, svc, authHeaders, `{"title":"x"}`)
		if rec.Code != http.StatusBadRequest || decodeBody(t, rec).Code != errcode.TODO_003 {
			t.Fatalf("expect 400 TODO_003, got %d", rec.Code)
		}
	})

	t.Run("unexpected error masked", func(t *testing.T) {
		svc := &stubService{err: errors.New("boom")}
		rec := doCreate(t, svc, authHeaders, `{"title":"x"}`)
		if rec.Code != http.StatusInternalServerError || decodeBody(t, rec).Code != errcode.TODO_006 {
			t.Fatalf("expect 500 TODO_006, got %d", rec.Code)
		}
	})

	t.Run("wrong method", func(t *testing.T) {
		ctrl := NewTodoController(&stubService{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		mux := http.NewServeMux()
		ctrl.RegisterRoutes(mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/todo/create", nil))
		if decodeBody(t, rec).Code != errcode.TODO_002 {
			t.Fatalf("expect TODO_002")
		}
	})
}
