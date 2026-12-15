package todo

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(service TodoService) *httptest.Server {
	return httptest.NewServer(NewHTTPHandler(NewTodoController(service)))
}

// withTestTenant 模拟全局登录态拦截器，在服务端上下文中注入租户信息。
func withTestTenant(next http.Handler, tenantID int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := WithTenantContext(r.Context(), TenantContext{TenantID: tenantID})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func newAuthTestServer(service TodoService, tenantID int64) *httptest.Server {
	handler := withTestTenant(NewHTTPHandler(NewTodoController(service)), tenantID)
	return httptest.NewServer(handler)
}

func TestHTTPHandlerCreateSuccess(t *testing.T) {
	// Arrange
	server := newAuthTestServer(NewTodoService(NewMemoryRepository(), fixedNow), 7)
	defer server.Close()
	body := `{"title":"整理周报","description":"汇总本周进展"}`

	// Act
	req, err := http.NewRequest(http.MethodPost, server.URL+RouteCreateTodo, strings.NewReader(body))
	if err != nil {
		t.Fatalf("build request failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.Client().Do(req)

	// Assert
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	var got APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}
	if got.Code != RespCodeSuccess || got.Msg != "SUCCESS" {
		t.Fatalf("unexpected code/msg: %d %q", got.Code, got.Msg)
	}
	if got.Data == nil || got.Data.ID != 1 || got.Data.Title != "整理周报" {
		t.Fatalf("unexpected data %+v", got.Data)
	}
}

func TestHTTPHandlerEmptyBodyReturnsParamError(t *testing.T) {
	server := newAuthTestServer(NewTodoService(NewMemoryRepository(), fixedNow), 7)
	defer server.Close()
	req, err := http.NewRequest(http.MethodPost, server.URL+RouteCreateTodo, nil)
	if err != nil {
		t.Fatalf("build request failed: %v", err)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	var got APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}
	if got.Code != RespCodeInvalidParam {
		t.Fatalf("expected param error code %d, got %d", RespCodeInvalidParam, got.Code)
	}
}

func TestHTTPHandlerInvalidJSONReturnsParamError(t *testing.T) {
	server := newAuthTestServer(NewTodoService(NewMemoryRepository(), fixedNow), 7)
	defer server.Close()
	req, err := http.NewRequest(http.MethodPost, server.URL+RouteCreateTodo, bytes.NewBufferString(`{"title":`))
	if err != nil {
		t.Fatalf("build request failed: %v", err)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	var got APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}
	if got.Code != RespCodeInvalidParam {
		t.Fatalf("expected param error code %d, got %d", RespCodeInvalidParam, got.Code)
	}
}

func TestHTTPHandlerMethodNotAllowed(t *testing.T) {
	server := newTestServer(NewTodoService(NewMemoryRepository(), fixedNow))
	defer server.Close()
	resp, err := server.Client().Get(server.URL + RouteCreateTodo)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", resp.StatusCode)
	}
}

func TestHTTPHandlerMissingTenantContextReturnsInvalidTenant(t *testing.T) {
	server := newTestServer(NewTodoService(NewMemoryRepository(), fixedNow))
	defer server.Close()
	resp, err := server.Client().Post(server.URL+RouteCreateTodo, "application/json",
		strings.NewReader(`{"title":"整理周报"}`))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	var got APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}
	if got.Code != RespCodeInvalidTenant {
		t.Fatalf("expected invalid tenant code %d, got %d", RespCodeInvalidTenant, got.Code)
	}
	if got.Data != nil {
		t.Fatalf("expected nil data, got %+v", got.Data)
	}
}

func TestEnvFeatureSwitch(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{"false", false},
		{"0", false},
		{"off", false},
		{"NO", false},
		{"true", true},
		{"", true},
	}
	for _, tc := range cases {
		sw := EnvFeatureSwitch{Lookup: func(string) (string, bool) { return tc.raw, true }}
		if got := sw.Enabled(SwitchTodoCreateEnabled); got != tc.want {
			t.Fatalf("raw %q: expected %v, got %v", tc.raw, tc.want, got)
		}
	}
}

func TestTenantContextRoundTrip(t *testing.T) {
	ctx := WithTenantContext(context.Background(), TenantContext{TenantID: 9})
	tenant, ok := TenantFromContext(ctx)
	if !ok || tenant.TenantID != 9 {
		t.Fatalf("expected tenant 9, got %+v ok=%v", tenant, ok)
	}
	if TraceIDFromContext(ctx) != "" {
		t.Fatal("expected empty trace id")
	}
}
