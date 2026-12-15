package todo

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ==================== RequireLogin（登录态校验，6.4.2.3/R03）测试 ====================

func TestRequireLoginShouldInjectCreatorIDWhenHeaderValid(t *testing.T) {
	// Arrange
	gotCreator := ""
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		gotCreator, _ = creatorIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/todo/item", nil)
	req.Header.Set(creatorIDHeader, "u10001")
	w := httptest.NewRecorder()

	// Act
	RequireLogin(next).ServeHTTP(w, req)

	// Assert
	if !called {
		t.Fatal("next handler should be called")
	}
	if gotCreator != "u10001" {
		t.Errorf("creator in context = %q, want u10001", gotCreator)
	}
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestRequireLoginShouldReturn401WhenHeaderMissingOrInvalid(t *testing.T) {
	cases := []struct {
		name      string
		creatorID string
		setHeader bool
	}{
		{"头缺失", "", false},
		{"头为空白", "   ", true},
		{"头超过64字符", strings.Repeat("u", 65), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Arrange
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
			})
			req := httptest.NewRequest(http.MethodPost, "/api/todo/item", nil)
			if c.setHeader {
				req.Header.Set(creatorIDHeader, c.creatorID)
			}
			w := httptest.NewRecorder()

			// Act
			RequireLogin(next).ServeHTTP(w, req)

			// Assert
			if called {
				t.Error("next handler should NOT be called")
			}
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", w.Code)
			}
			resp := decodeAPIResponse(t, w)
			if resp.Code != CodeUnauthorized {
				t.Errorf("code = %q, want %q", resp.Code, CodeUnauthorized)
			}
			if resp.Msg != "未登录或登录态失效" {
				t.Errorf("msg = %q, want 未登录或登录态失效", resp.Msg)
			}
			if len(resp.Data) != 0 {
				t.Errorf("data = %v, want 空对象", resp.Data)
			}
		})
	}
}
