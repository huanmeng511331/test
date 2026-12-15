package todo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleCreateTrailingGarbage(t *testing.T) {
	repo := &fakeRepo{nextID: 1}
	server := newTestServer(repo)
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create",
		strings.NewReader(`{"title":"x"} GARBAGE`))
	req.Header.Set("X-User-Id", "user-1")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	var body envelopeResp
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Code != CodeParamInvalid {
		t.Fatalf("got code %s want %s", body.Code, CodeParamInvalid)
	}
	if len(repo.inserted) != 0 {
		t.Fatalf("trailing garbage must not insert, got %d", len(repo.inserted))
	}
}

func TestRateLimiterBurstAndRefill(t *testing.T) {
	limiter := newUserRateLimiter(20, 2)
	if !limiter.allow("u1") || !limiter.allow("u1") {
		t.Fatalf("first two requests should pass")
	}
	if limiter.allow("u1") {
		t.Fatalf("third immediate request should be limited")
	}
	if !limiter.allow("u2") {
		t.Fatalf("limit must be per user")
	}
}

func TestMetricsObserve(t *testing.T) {
	m := NewMetrics()
	m.Observe(CodeOK, 10e6)
	m.Observe(CodeParamInvalid, 5e6)
	snap := m.Snapshot()
	if snap[CodeOK] != 1 || snap[CodeParamInvalid] != 1 {
		t.Fatalf("unexpected metrics: %+v", snap)
	}
}
