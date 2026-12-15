package common

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthInterceptorRejectsMissingUser(t *testing.T) {
	reached := false
	handler := AuthInterceptor(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("business handler must not be reached")
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Code != CodeUnauthorized {
		t.Fatalf("got body %s", rec.Body.String())
	}
}

func TestAuthInterceptorInjectsUser(t *testing.T) {
	var got UserContext
	handler := AuthInterceptor(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := UserFromContext(r.Context())
		if !ok {
			t.Fatalf("user context missing")
		}
		got = user
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", nil)
	req.Header.Set("X-User-Id", "user-1")
	req.Header.Set("X-Tenant-Id", "12")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got.UserID != "user-1" || got.TenantID != 12 {
		t.Fatalf("unexpected user context: %+v", got)
	}
}

func TestAuthInterceptorInvalidTenant(t *testing.T) {
	reached := false
	handler := AuthInterceptor(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", nil)
	req.Header.Set("X-User-Id", "user-1")
	req.Header.Set("X-Tenant-Id", "abc")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if reached {
		t.Fatalf("invalid tenant must be rejected")
	}
}
