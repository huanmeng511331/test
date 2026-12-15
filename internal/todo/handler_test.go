package todo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newHandlerMux() *http.ServeMux {
	handler := NewTodoHandler(NewTodoServiceImpl(NewMemoryTodoRepository()))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	return mux
}

func doRequest(mux *http.ServeMux, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func validHeaders() map[string]string {
	return map[string]string{HeaderUserID: "10", HeaderTenantID: "20"}
}

func TestHandleCreate_Success(t *testing.T) {
	mux := newHandlerMux()
	rec := doRequest(mux, http.MethodPost, "/api/todo/create", `{"itemName":"整理周报"}`, validHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	var result Result
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if result.Code != CodeOK || result.Msg != MsgSuccess {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHandleCreate_MethodNotAllowed(t *testing.T) {
	rec := doRequest(newHandlerMux(), http.MethodGet, "/api/todo/create", "", validHeaders())
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", rec.Code)
	}
}

func TestHandleCreate_InvalidJSON(t *testing.T) {
	rec := doRequest(newHandlerMux(), http.MethodPost, "/api/todo/create", "{bad", validHeaders())
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestHandleCreate_MissingIdentity(t *testing.T) {
	rec := doRequest(newHandlerMux(), http.MethodPost, "/api/todo/create", `{"itemName":"x"}`, nil)
	var result Result
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if result.Code != CodeSupport001 {
		t.Fatalf("want SUPPORT_001, got %+v", result)
	}
}

func TestHandleGet_Success(t *testing.T) {
	mux := newHandlerMux()
	doRequest(mux, http.MethodPost, "/api/todo/create", `{"itemName":"x"}`, validHeaders())
	rec := doRequest(mux, http.MethodGet, "/api/todo/get?id=1", "", validHeaders())
	var result Result
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if result.Code != CodeOK {
		t.Fatalf("want OK, got %+v", result)
	}
}

func TestHandleGet_InvalidID(t *testing.T) {
	rec := doRequest(newHandlerMux(), http.MethodGet, "/api/todo/get?id=0", "", validHeaders())
	var result Result
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if result.Code != CodeTodo003 {
		t.Fatalf("want TODO_003, got %+v", result)
	}
}
