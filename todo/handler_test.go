package todo

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler(repo TodoRepository, enabled bool) *TodoHandler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := NewTodoService(repo, logger, nil)
	return NewTodoHandler(svc, logger, func() bool { return enabled }, nil)
}

func doCreate(h *TodoHandler, body string, userID string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", strings.NewReader(body))
	if userID != "" {
		req.Header.Set("X-User-Id", userID)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandleCreate_Success(t *testing.T) {
	repo := &fakeRepo{}
	h := newTestHandler(repo, true)
	body := `{"itemName":"整理周会纪要","description":"汇总进展","clientRequestId":"3f2c9a6e-8c1f-4d2b-9a77-1c2e4b6d8f01"}`
	rec := doCreate(h, body, "u1")
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if resp.Code != CodeOK || resp.Data == nil {
		t.Fatalf("unexpected response: %+v", resp)
	}
	data, _ := resp.Data.(map[string]any)
	statusVal, ok := data["status"].(float64)
	if !ok || data["itemName"] != "整理周会纪要" || statusVal != 0 {
		t.Fatalf("unexpected data: %v", data)
	}
}

func TestHandleCreate_Errors(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		userID     string
		enabled    bool
		wantStatus int
		wantCode   string
	}{
		{"no login", `{"itemName":"n","clientRequestId":"r1"}`, "", true, http.StatusUnauthorized, CodeNoLoginUser},
		{"empty name", `{"itemName":"  ","clientRequestId":"r1"}`, "u1", true, http.StatusBadRequest, CodeNameEmpty},
		{"bad json", `not-json`, "u1", true, http.StatusBadRequest, CodeInvalidParam},
		{"unknown field", `{"itemName":"n","clientRequestId":"r1","userId":"evil"}`, "u1", true, http.StatusBadRequest, CodeInvalidParam},
		{"feature disabled", `{"itemName":"n","clientRequestId":"r1"}`, "u1", false, http.StatusServiceUnavailable, CodeFeatureDisabled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doCreate(newTestHandler(&fakeRepo{}, tc.enabled), tc.body, tc.userID)
			if rec.Code != tc.wantStatus {
				t.Fatalf("want status %d, got %d body=%s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			var resp Response
			_ = json.Unmarshal(rec.Body.Bytes(), &resp)
			if resp.Code != tc.wantCode {
				t.Fatalf("want code %s, got %s", tc.wantCode, resp.Code)
			}
		})
	}
}

func TestHandleCreate_WrongMethod(t *testing.T) {
	mux := http.NewServeMux()
	newTestHandler(&fakeRepo{}, true).RegisterRoutes(mux)
	req := httptest.NewRequest(http.MethodGet, "/api/todo/create", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", rec.Code)
	}
	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Code != CodeInvalidParam {
		t.Fatalf("want code %s, got %s err=%v", CodeInvalidParam, resp.Code, err)
	}
}

func TestRequireGatewaySecret(t *testing.T) {
	mux := http.NewServeMux()
	newTestHandler(&fakeRepo{}, true).RegisterRoutes(mux)
	gw := RequireGatewaySecret("s3cret", nil, mux)

	req := httptest.NewRequest(http.MethodPost, "/api/todo/create",
		strings.NewReader(`{"itemName":"n","clientRequestId":"r1"}`))
	req.Header.Set("X-User-Id", "u1")
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing secret should be rejected, got %d", rec.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/todo/create",
		strings.NewReader(`{"itemName":"n","clientRequestId":"r1"}`))
	req2.Header.Set("X-User-Id", "u1")
	req2.Header.Set(GatewaySecretHeader, "s3cret")
	rec2 := httptest.NewRecorder()
	gw.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("valid secret should pass, got %d body=%s", rec2.Code, rec2.Body.String())
	}
}

func TestHandleCreate_UserFromHeaderOnly(t *testing.T) {
	repo := &fakeRepo{}
	body := `{"itemName":"n","description":"d","clientRequestId":"r1","userId":"evil"}`
	rec := doCreate(newTestHandler(repo, true), body, "real-user")
	if rec.Code != http.StatusBadRequest || len(repo.items) != 0 {
		t.Fatalf("unknown user field must be rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
	body2 := `{"itemName":"n","description":"d","clientRequestId":"r2"}`
	rec = doCreate(newTestHandler(repo, true), body2, "real-user")
	if rec.Code != http.StatusOK || repo.items[0].UserID != "real-user" {
		t.Fatalf("user should come from login context, got status=%d", rec.Code)
	}
}
