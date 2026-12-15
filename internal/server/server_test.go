package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todo/internal/todo"
)

func newTestHandler() http.Handler {
	return New(todo.NewStore()).Routes()
}

func postJSON(h http.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateTodoSuccess(t *testing.T) {
	rec := postJSON(newTestHandler(), `{"name":"写周报","description":"整理本周进展并同步给团队"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type %q, got %q", "application/json", got)
	}

	var got todo.Todo
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if got.ID != "todo-000001" {
		t.Errorf("expected ID %q, got %q", "todo-000001", got.ID)
	}
	if got.Name != "写周报" {
		t.Errorf("expected Name %q, got %q", "写周报", got.Name)
	}
	if got.Description != "整理本周进展并同步给团队" {
		t.Errorf("expected Description %q, got %q", "整理本周进展并同步给团队", got.Description)
	}
	if got.CreatedAt.IsZero() {
		t.Error("expected non-zero createdAt")
	}
}

func TestCreateTodoBlankNameReturns400(t *testing.T) {
	rec := postJSON(newTestHandler(), `{"name":"   ","description":"名称仅空格"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d for blank name, got %d", http.StatusBadRequest, rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "name is required") {
		t.Errorf("expected error message about name, got %q", body)
	}
}

func TestCreateTodoInvalidJSONReturns400(t *testing.T) {
	rec := postJSON(newTestHandler(), `{not json`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d for invalid JSON, got %d", http.StatusBadRequest, rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "invalid JSON body") {
		t.Errorf("expected error message about JSON, got %q", body)
	}
}

func TestCreateTodoRejectsNonPost(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/todos", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d for GET, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("expected Allow header %q, got %q", http.MethodPost, got)
	}
}
