package todo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestRouter() http.Handler {
	service := NewTodoItemServiceImpl(NewMemoryTodoItemRepository())
	return NewRouter(service)
}

func TestCreateTodoItemHandler_Success(t *testing.T) {
	// Arrange
	router := newTestRouter()
	body := `{"itemName":"提交周报","itemDesc":"周五前完成"}`
	req := httptest.NewRequest(http.MethodPost, "/api/todo/items", strings.NewReader(body))
	req.Header.Set(HeaderCreatorID, "emp001")
	req.Header.Set(HeaderTenantID, "7")
	recorder := httptest.NewRecorder()

	// Act
	router.ServeHTTP(recorder, req)

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	var result struct {
		Code string               `json:"code"`
		Msg  string               `json:"msg"`
		Data CreateTodoItemResult `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Code != CodeOK || result.Data.ID != 1 || result.Data.ItemName != "提交周报" {
		t.Errorf("unexpected response: %+v", result)
	}
}

func TestCreateTodoItemHandler_MissingLogin(t *testing.T) {
	// Arrange
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodPost, "/api/todo/items", strings.NewReader(`{"itemName":"x"}`))
	recorder := httptest.NewRecorder()

	// Act
	router.ServeHTTP(recorder, req)

	// Assert
	var result Result
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Code != CodeTodo004 {
		t.Errorf("code = %s, want TODO_004", result.Code)
	}
}

func TestCreateTodoItemHandler_InvalidJSON(t *testing.T) {
	// Arrange
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodPost, "/api/todo/items", strings.NewReader(`not-json`))
	req.Header.Set(HeaderCreatorID, "emp001")
	recorder := httptest.NewRecorder()

	// Act
	router.ServeHTTP(recorder, req)

	// Assert
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	var result Result
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Code != CodeTodo000 {
		t.Errorf("code = %s, want TODO_000", result.Code)
	}
}

func TestCreateTodoItemHandler_MethodNotAllowed(t *testing.T) {
	// Arrange
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/todo/items", nil)
	req.Header.Set(HeaderCreatorID, "emp001")
	recorder := httptest.NewRecorder()

	// Act
	router.ServeHTTP(recorder, req)

	// Assert
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", recorder.Code)
	}
}
