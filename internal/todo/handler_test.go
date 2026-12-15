package todo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeAuthenticator struct {
	auth AuthContext
	ok   bool
}

func (f fakeAuthenticator) Authenticate(_ *http.Request) (AuthContext, bool) {
	return f.auth, f.ok
}

func newTestHandler(repo *fakeRepository, auth Authenticator) *Handler {
	svc := NewTodoServiceImpl(repo)
	return NewHandler(svc, auth)
}

func doRequest(h *Handler, method, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/todo/create", strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) apiResponse {
	t.Helper()
	var resp apiResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response body %q: %v", rec.Body.String(), err)
	}
	return resp
}

func TestHandler_should_returnOKAndId_when_requestValid(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	auth := fakeAuthenticator{
		auth: AuthContext{UserID: 2001, TenantID: 1001, Permissions: []string{PermissionTodoCreate}},
		ok:   true,
	}
	h := newTestHandler(repo, auth)
	body := `{"title":"提交周报","description":"整理本周项目进展与下周计划"}`

	// Act
	rec := doRequest(h, http.MethodPost, body, nil)

	// Assert
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	resp := decodeResponse(t, rec)
	if resp.Result != ResultOK {
		t.Fatalf("expected result OK, got %q", resp.Result)
	}
	if resp.Msg != "SUCCESS" {
		t.Fatalf("expected msg SUCCESS, got %q", resp.Msg)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("expected data object, got %T", resp.Data)
	}
	id, ok := data["id"].(float64)
	if !ok || id != 1 {
		t.Fatalf("expected data.id 1, got %v", data["id"])
	}
	item := repo.last()
	if item.TenantID != 1001 || item.UserID != 2001 {
		t.Fatalf("expected tenant/user injected from auth context, got %+v", item)
	}
}

func TestHandler_should_returnTodo002_when_notAuthenticated(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	h := newTestHandler(repo, fakeAuthenticator{ok: false})

	// Act
	rec := doRequest(h, http.MethodPost, `{"title":"提交周报"}`, nil)

	// Assert
	resp := decodeResponse(t, rec)
	if resp.Result != CodeUnauthenticated {
		t.Fatalf("expected %s, got %q", CodeUnauthenticated, resp.Result)
	}
	if len(repo.inserted) != 0 {
		t.Fatal("repository must not be called when unauthenticated")
	}
}

func TestHandler_should_returnTodo005_when_noPermission(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	auth := fakeAuthenticator{auth: AuthContext{UserID: 2001, TenantID: 1001}, ok: true}
	h := newTestHandler(repo, auth)

	// Act
	rec := doRequest(h, http.MethodPost, `{"title":"提交周报"}`, nil)

	// Assert
	resp := decodeResponse(t, rec)
	if resp.Result != CodeNoPermission {
		t.Fatalf("expected %s, got %q", CodeNoPermission, resp.Result)
	}
	if len(repo.inserted) != 0 {
		t.Fatal("repository must not be called when permission missing")
	}
}

func TestHandler_should_ignoreClientSuppliedTenantAndUserId(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	auth := fakeAuthenticator{
		auth: AuthContext{UserID: 2001, TenantID: 1001, Permissions: []string{PermissionTodoCreate}},
		ok:   true,
	}
	h := newTestHandler(repo, auth)
	body := `{"title":"提交周报","tenant_id":999,"user_id":888,"tenantId":999,"userId":888}`

	// Act
	doRequest(h, http.MethodPost, body, nil)

	// Assert
	item := repo.last()
	if item == nil {
		t.Fatal("expected insert called")
	}
	if item.TenantID != 1001 || item.UserID != 2001 {
		t.Fatalf("client supplied tenant/user must be ignored, got %+v", item)
	}
}

func TestHandler_should_returnTodo001_when_invalidJSON(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	auth := fakeAuthenticator{
		auth: AuthContext{UserID: 2001, TenantID: 1001, Permissions: []string{PermissionTodoCreate}},
		ok:   true,
	}
	h := newTestHandler(repo, auth)

	// Act
	rec := doRequest(h, http.MethodPost, `{"title":`, nil)

	// Assert
	resp := decodeResponse(t, rec)
	if resp.Result != CodeTitleEmpty {
		t.Fatalf("expected %s, got %q", CodeTitleEmpty, resp.Result)
	}
}

func TestHandler_should_returnTodo001_when_titleMissing(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	auth := fakeAuthenticator{
		auth: AuthContext{UserID: 2001, TenantID: 1001, Permissions: []string{PermissionTodoCreate}},
		ok:   true,
	}
	h := newTestHandler(repo, auth)

	// Act
	rec := doRequest(h, http.MethodPost, `{"description":"仅描述"}`, nil)

	// Assert
	resp := decodeResponse(t, rec)
	if resp.Result != CodeTitleEmpty {
		t.Fatalf("expected %s, got %q", CodeTitleEmpty, resp.Result)
	}
}

func TestHandler_should_return405_when_methodNotPost(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	h := newTestHandler(repo, fakeAuthenticator{ok: true})

	// Act
	rec := doRequest(h, http.MethodGet, "", nil)

	// Assert
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestHandler_should_returnTodo006_when_featureDisabled(t *testing.T) {
	// Arrange
	repo := &fakeRepository{}
	auth := fakeAuthenticator{
		auth: AuthContext{UserID: 2001, TenantID: 1001, Permissions: []string{PermissionTodoCreate}},
		ok:   true,
	}
	h := NewHandlerWithGate(NewTodoServiceImpl(repo), auth, NewFeatureGate(false, nil))

	// Act
	rec := doRequest(h, http.MethodPost, `{"title":"提交周报"}`, nil)

	// Assert
	resp := decodeResponse(t, rec)
	if resp.Result != CodeFeatureDisabled {
		t.Fatalf("expected %s, got %q", CodeFeatureDisabled, resp.Result)
	}
	if len(repo.inserted) != 0 {
		t.Fatal("repository must not be called when feature disabled")
	}
}
