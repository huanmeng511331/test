package common

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthInterceptorRequiresSignatureWhenConfigured(t *testing.T) {
	t.Setenv("TODO_GATEWAY_SIGN_SECRET", "s3cret")
	reached := false
	handler := AuthInterceptor(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", nil)
	req.Header.Set("X-User-Id", "user-1")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if reached {
		t.Fatalf("unsigned identity must be rejected")
	}

	mac := hmac.New(sha256.New, []byte("s3cret"))
	mac.Write([]byte("user-1:"))
	req.Header.Set("X-Gateway-Signature", hex.EncodeToString(mac.Sum(nil)))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if !reached {
		t.Fatalf("signed identity should pass")
	}
}
