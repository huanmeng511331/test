package todo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todo-service/internal/common"
)

func newTestServer(repo TodoRepository) http.Handler {
	svc := NewTodoService(repo, nil)
	ctrl := NewTodoController(svc)
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return common.AuthInterceptor(mux)
}

type envelopeResp struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func TestHandleCreateSuccess(t *testing.T) {
	repo := &fakeRepo{nextID: 42}
	server := newTestServer(repo)

	req := httptest.NewRequest(http.MethodPost, "/api/todo/create",
		strings.NewReader(`{"title":"提交周报","description":"周五前提交"}`))
	req.Header.Set("X-User-Id", "user-1")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d want 200", rec.Code)
	}
	var body envelopeResp
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Code != CodeOK || body.Msg != CodeMsgOK {
		t.Fatalf("unexpected envelope: %+v", body)
	}
	var data struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body.Data, &data); err != nil || data.ID != 42 {
		t.Fatalf("unexpected data: %s", string(body.Data))
	}
}

func TestHandleCreateMissingLogin(t *testing.T) {
	server := newTestServer(&fakeRepo{nextID: 1})
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create",
		strings.NewReader(`{"title":"x"}`))
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	var body envelopeResp
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Code != CodeUnauthorized {
		t.Fatalf("got code %s want %s", body.Code, CodeUnauthorized)
	}
}

func TestHandleCreateInvalidJSON(t *testing.T) {
	server := newTestServer(&fakeRepo{nextID: 1})
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", strings.NewReader(`{bad json`))
	req.Header.Set("X-User-Id", "user-1")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	var body envelopeResp
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Code != CodeParamInvalid {
		t.Fatalf("got code %s want %s", body.Code, CodeParamInvalid)
	}
}

func TestHandleCreateEmptyBody(t *testing.T) {
	server := newTestServer(&fakeRepo{nextID: 1})
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", nil)
	req.Header.Set("X-User-Id", "user-1")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	var body envelopeResp
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Code != CodeParamInvalid {
		t.Fatalf("got code %s want %s", body.Code, CodeParamInvalid)
	}
}

func TestHandleCreateWrongMethod(t *testing.T) {
	server := newTestServer(&fakeRepo{nextID: 1})
	req := httptest.NewRequest(http.MethodGet, "/api/todo/create", nil)
	req.Header.Set("X-User-Id", "user-1")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	var body envelopeResp
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Code != CodeParamInvalid {
		t.Fatalf("got code %s want %s", body.Code, CodeParamInvalid)
	}
}

func TestHandleCreateIgnoresClientOwnershipFields(t *testing.T) {
	repo := &fakeRepo{nextID: 7}
	server := newTestServer(repo)
	ctx := common.WithUserContext(context.Background(), common.UserContext{UserID: "u1", TenantID: 3})
	svc := NewTodoService(repo, nil)
	resp, err := svc.CreateTodo(ctx, CreateTodoRequest{Title: "t"})
	if err != nil || resp.ID != 7 {
		t.Fatalf("service direct call failed: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create",
		strings.NewReader(`{"title":"t","creator_id":"hacker","tenant_id":999,"is_deleted":1}`))
	req.Header.Set("X-User-Id", "u2")
	req.Header.Set("X-Tenant-Id", "5")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if len(repo.inserted) != 2 {
		t.Fatalf("expected 2 inserts, got %d", len(repo.inserted))
	}
	// second insert came from HTTP request; server must override ownership fields
	last := repo.inserted[1]
	if last.CreatorID != "u2" || last.TenantID != 5 || last.IsDeleted != IsDeletedNo {
		t.Fatalf("client supplied fields must be ignored: %+v", last)
	}
}
