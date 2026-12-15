package todo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMemoryMetricsRecordsCoreSignals(t *testing.T) {
	m := NewMemoryMetrics()
	m.IncRequest()
	m.ObserveLatency(5 * time.Millisecond)
	m.IncResultCode(CodeOK)
	m.ObserveDBWrite(3 * time.Millisecond)
	m.IncTenantCreate(9)

	if m.Requests() != 1 {
		t.Fatalf("expected 1 request, got %d", m.Requests())
	}
	if m.ResultCodeCount(CodeOK) != 1 {
		t.Fatalf("expected OK count 1, got %d", m.ResultCodeCount(CodeOK))
	}
	if m.TenantCreateCount(9) != 1 {
		t.Fatalf("expected tenant create count 1, got %d", m.TenantCreateCount(9))
	}
	if m.DBWriteCount() != 1 {
		t.Fatalf("expected 1 db write sample, got %d", m.DBWriteCount())
	}
	rendered := m.Render()
	for _, want := range []string{
		"todo_requests_total 1",
		`todo_result_codes_total{code="OK"} 1`,
		`todo_tenant_create_total{tenant_id="9"} 1`,
		"todo_request_duration_ms_count 1",
		"todo_db_write_duration_ms_count 1",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("render missing %q:\n%s", want, rendered)
		}
	}
}

func TestControllerRecordsMetricsOnSuccessAndFailure(t *testing.T) {
	metrics := NewMemoryMetrics()
	svc := &stubService{result: CreateTodoResult{
		ID:        1,
		Title:     "x",
		Status:    StatusPending,
		GmtCreate: time.Date(2026, 12, 15, 10, 20, 30, 0, time.UTC),
	}}
	c := NewTodoController(svc, slog.New(slog.NewTextHandler(io.Discard, nil)), StaticSwitch(true), WithMetrics(metrics))
	rec := postCreate(c, `{"title":"x"}`, map[string]string{HeaderCreatorID: "u-1"})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if metrics.Requests() != 1 || metrics.ResultCodeCount(CodeOK) != 1 {
		t.Fatalf("success metrics not recorded: requests=%d ok=%d", metrics.Requests(), metrics.ResultCodeCount(CodeOK))
	}

	metrics2 := NewMemoryMetrics()
	svc2 := &stubService{err: ErrTitleEmpty()}
	c2 := NewTodoController(svc2, slog.New(slog.NewTextHandler(io.Discard, nil)), StaticSwitch(true), WithMetrics(metrics2))
	postCreate(c2, `{"title":"x"}`, map[string]string{HeaderCreatorID: "u-1"})
	if metrics2.ResultCodeCount(CodeTitleEmpty) != 1 {
		t.Fatalf("error code metric not recorded: %s", metrics2.Render())
	}
}

func TestControllerTrailingJSONRejected(t *testing.T) {
	rec := postCreate(newTestController(&stubService{}, true), `{"title":"x"}garbage`, map[string]string{HeaderCreatorID: "u-1"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), CodeInvalidRequest) {
		t.Fatalf("expected 400 TODO_004 for trailing data, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestControllerMethodNotAllowedCode(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/todo/create", nil)
	rec := httptest.NewRecorder()
	newTestController(&stubService{}, true).handleCreate(rec, req)
	if rec.Code != http.StatusMethodNotAllowed || !strings.Contains(rec.Body.String(), CodeMethodNotAllowed) {
		t.Fatalf("expected 405 TODO_405, got %d %s", rec.Code, rec.Body.String())
	}
}

type stubPinger struct {
	err   error
	calls int
}

func (p *stubPinger) PingContext(ctx context.Context) error {
	p.calls++
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("health check context has no deadline")
	}
	return p.err
}

func TestHealthzChecksDB(t *testing.T) {
	pinger := &stubPinger{}
	c := NewTodoController(&stubService{}, slog.New(slog.NewTextHandler(io.Discard, nil)), StaticSwitch(true), WithPinger(pinger))
	rec := httptest.NewRecorder()
	c.handleHealthz(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK || pinger.calls != 1 {
		t.Fatalf("expected 200 with ping, got %d calls=%d", rec.Code, pinger.calls)
	}

	pinger.err = errors.New("db down")
	rec = httptest.NewRecorder()
	c.handleHealthz(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when db unreachable, got %d", rec.Code)
	}
}

func TestMetricsEndpoint(t *testing.T) {
	m := NewMemoryMetrics()
	m.IncRequest()
	c := NewTodoController(&stubService{}, slog.New(slog.NewTextHandler(io.Discard, nil)), StaticSwitch(true), WithMetrics(m))
	rec := httptest.NewRecorder()
	c.handleMetrics(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "todo_requests_total 1") {
		t.Fatalf("unexpected metrics response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestServiceRecordsDBWriteMetric(t *testing.T) {
	repo := &fakeRepo{id: 10001}
	metrics := NewMemoryMetrics()
	svc := NewTodoService(repo, fakeIdentity{identity: Identity{TenantID: 7, CreatorID: "u-1"}}, WithServiceMetrics(metrics))
	if _, err := svc.CreateTodo(context.Background(), CreateTodoRequest{Title: "ok"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metrics.DBWriteCount() != 1 || metrics.TenantCreateCount(7) != 1 {
		t.Fatalf("service metrics not recorded:\n%s", metrics.Render())
	}
}

func TestControllerWithGWVerifierRejectsInvalidSignature(t *testing.T) {
	cfg := []byte(`{"title":"x"}`)
	_ = cfg
	svc := &stubService{result: CreateTodoResult{ID: 1, Title: "x", GmtCreate: time.Now()}}
	c := NewTodoController(svc, slog.New(slog.NewTextHandler(io.Discard, nil)), StaticSwitch(true),
		WithGatewayVerifier(NewHMACGatewayVerifier("secret")))
	rec := postCreate(c, `{"title":"x"}`, map[string]string{HeaderCreatorID: "u-1"})
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), CodeIdentityMissing) {
		t.Fatalf("expected 401 TODO_006 for unsigned request, got %d %s", rec.Code, rec.Body.String())
	}
	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
}
