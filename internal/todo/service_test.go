package todo

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

type stubRepo struct {
	mu       sync.Mutex
	inserted *Todo
	inserts  int
	id       int64
	err      error
	hasDdl   bool
	block    bool
}

func (r *stubRepo) Insert(ctx context.Context, todo *Todo) (int64, error) {
	r.mu.Lock()
	r.inserts++
	r.hasDdl = false
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= DBTimeout {
		r.hasDdl = true
	}
	r.mu.Unlock()
	if r.block {
		<-ctx.Done()
		return 0, ctx.Err()
	}
	if r.err != nil {
		return 0, r.err
	}
	r.mu.Lock()
	r.inserted = todo
	r.mu.Unlock()
	return r.id, nil
}

func fixedNow() time.Time {
	return time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
}

func assertBizCode(t *testing.T, err error, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error code %s, got nil", wantCode)
	}
	bizErr, ok := err.(*BizError)
	if !ok {
		t.Fatalf("expected *BizError, got %T", err)
	}
	if bizErr.Code != wantCode {
		t.Fatalf("expected code %s, got %s", wantCode, bizErr.Code)
	}
}

type stubSwitch struct {
	enabled bool
}

func (s stubSwitch) Enabled(string) bool {
	return s.enabled
}

func TestCreateTodoSuccess(t *testing.T) {
	// Arrange
	repo := &stubRepo{id: 1001}
	svc := NewTodoService(repo, fixedNow)

	// Act
	resp, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{
		Title:       "  整理周报  ",
		Description: "汇总本周进展与下周计划",
	})

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != 1001 {
		t.Fatalf("expected id 1001, got %d", resp.ID)
	}
	if resp.Title != "整理周报" {
		t.Fatalf("expected trimmed title, got %q", resp.Title)
	}
	if resp.Description != "汇总本周进展与下周计划" {
		t.Fatalf("unexpected description %q", resp.Description)
	}
	if resp.GmtCreate != "2026-12-15 10:00:00" {
		t.Fatalf("unexpected gmtCreate %q", resp.GmtCreate)
	}
	if repo.inserted == nil || repo.inserted.TenantID != 7 {
		t.Fatalf("expected tenant 7 persisted, got %+v", repo.inserted)
	}
	if !repo.hasDdl {
		t.Fatalf("expected repository insert to receive a %v deadline", DBTimeout)
	}
}

func TestCreateTodoEmptyTitle(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "   "})
	assertBizCode(t, err, CodeEmptyTitle)
}

func TestCreateTodoTitleAtMaxLengthAllowed(t *testing.T) {
	repo := &stubRepo{id: 1}
	svc := NewTodoService(repo, fixedNow)
	title := strings.Repeat("a", MaxTitleLength)

	resp, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: title})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Title != title {
		t.Fatalf("expected %d-char title persisted, got len %d", MaxTitleLength, len(resp.Title))
	}
}

func TestCreateTodoTitleTooLong(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7},
		CreateTodoRequest{Title: strings.Repeat("a", MaxTitleLength+1)})
	assertBizCode(t, err, CodeTitleTooLong)
}

func TestCreateTodoDescriptionAtMaxLengthAllowed(t *testing.T) {
	repo := &stubRepo{id: 1}
	svc := NewTodoService(repo, fixedNow)
	desc := strings.Repeat("b", MaxDescriptionLength)

	resp, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7},
		CreateTodoRequest{Title: "ok", Description: desc})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Description) != MaxDescriptionLength {
		t.Fatalf("expected %d-char description, got %d", MaxDescriptionLength, len(resp.Description))
	}
}

func TestCreateTodoDescriptionTooLong(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7},
		CreateTodoRequest{Title: "ok", Description: strings.Repeat("b", MaxDescriptionLength+1)})
	assertBizCode(t, err, CodeDescriptionTooLong)
}

func TestCreateTodoInvalidTenant(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 0}, CreateTodoRequest{Title: "ok"})
	assertBizCode(t, err, CodeInvalidTenant)
}

func TestCreateTodoNegativeTenant(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: -1}, CreateTodoRequest{Title: "ok"})
	assertBizCode(t, err, CodeInvalidTenant)
}

func TestCreateTodoSwitchDisabled(t *testing.T) {
	repo := &stubRepo{id: 1}
	svc := NewTodoServiceWithOptions(repo, fixedNow, ServiceOptions{Switch: stubSwitch{enabled: false}})

	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "ok"})

	assertBizCode(t, err, CodeSystemError)
	if repo.inserts != 0 {
		t.Fatalf("expected no insert when switch disabled, got %d", repo.inserts)
	}
}

func TestCreateTodoRepositoryFailure(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	repo := &stubRepo{err: errors.New("db timeout")}
	metrics := NewMemoryMetrics()
	svc := NewTodoServiceWithOptions(repo, fixedNow, ServiceOptions{Logger: logger, Metrics: metrics})
	ctx := WithTraceID(context.Background(), "trace-1")

	_, err := svc.CreateTodo(ctx, TenantContext{TenantID: 7},
		CreateTodoRequest{Title: "ok", Description: "敏感描述原文"})

	assertBizCode(t, err, CodeSystemError)
	if !strings.Contains(logs.String(), "db timeout") {
		t.Fatalf("expected error log to contain repository error, got %s", logs.String())
	}
	if !strings.Contains(logs.String(), "trace-1") {
		t.Fatalf("expected error log to contain trace id, got %s", logs.String())
	}
	if strings.Contains(logs.String(), "敏感描述原文") {
		t.Fatalf("expected log to exclude description, got %s", logs.String())
	}
	if metrics.Count(CodeSystemError) != 1 {
		t.Fatalf("expected 1 failure metric, got %d", metrics.Count(CodeSystemError))
	}
}

func TestCreateTodoSuccessRecordedInMetrics(t *testing.T) {
	metrics := NewMemoryMetrics()
	svc := NewTodoServiceWithOptions(&stubRepo{id: 1}, fixedNow, ServiceOptions{Metrics: metrics})

	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "ok"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metrics.Count(CodeSuccess) != 1 {
		t.Fatalf("expected 1 success metric, got %d", metrics.Count(CodeSuccess))
	}
}

func TestCreateTodoRepositoryTimeout(t *testing.T) {
	repo := &stubRepo{block: true}
	svc := NewTodoService(repo, fixedNow)

	start := time.Now()
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "ok"})

	assertBizCode(t, err, CodeSystemError)
	if time.Since(start) > DBTimeout+500*time.Millisecond {
		t.Fatalf("expected timeout near %v, took %v", DBTimeout, time.Since(start))
	}
}

func TestCreateTodoNilRepository(t *testing.T) {
	svc := NewTodoService(nil, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "ok"})
	assertBizCode(t, err, CodeSystemError)
}

func TestCreateTodoEmptyDescriptionAllowed(t *testing.T) {
	repo := &stubRepo{id: 1}
	svc := NewTodoService(repo, fixedNow)
	resp, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "ok"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Description != "" {
		t.Fatalf("expected empty description, got %q", resp.Description)
	}
}

func TestCreateTodoDuplicateTitleAllowed(t *testing.T) {
	repo := NewMemoryRepository()
	svc := NewTodoService(repo, fixedNow)
	ctx := context.Background()
	if _, err := svc.CreateTodo(ctx, TenantContext{TenantID: 7}, CreateTodoRequest{Title: "同名"}); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	resp, err := svc.CreateTodo(ctx, TenantContext{TenantID: 7}, CreateTodoRequest{Title: "同名"})
	if err != nil {
		t.Fatalf("second create failed: %v", err)
	}
	if resp.ID != 2 {
		t.Fatalf("expected id 2, got %d", resp.ID)
	}
}

func TestControllerCreate(t *testing.T) {
	repo := NewMemoryRepository()
	svc := NewTodoService(repo, fixedNow)
	ctrl := NewTodoController(svc)

	resp := ctrl.Create(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "整理周报", Description: "汇总"})
	if resp.Code != RespCodeSuccess || resp.Msg != "SUCCESS" {
		t.Fatalf("expected success response, got code=%d msg=%q", resp.Code, resp.Msg)
	}
	if resp.Data == nil {
		t.Fatal("expected non-nil data")
	}
	if resp.Data.ID != 1 || resp.Data.Title != "整理周报" || resp.Data.GmtCreate != "2026-12-15 10:00:00" {
		t.Fatalf("unexpected data %+v", resp.Data)
	}
}

func TestControllerCreateErrorCodeMapping(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	ctrl := NewTodoController(svc)
	cases := []struct {
		name     string
		tenant   TenantContext
		req      CreateTodoRequest
		wantCode int
	}{
		{"empty_title", TenantContext{TenantID: 7}, CreateTodoRequest{}, RespCodeEmptyTitle},
		{"title_too_long", TenantContext{TenantID: 7}, CreateTodoRequest{Title: strings.Repeat("a", MaxTitleLength+1)}, RespCodeTitleTooLong},
		{"desc_too_long", TenantContext{TenantID: 7}, CreateTodoRequest{Title: "ok", Description: strings.Repeat("b", MaxDescriptionLength+1)}, RespCodeDescriptionTooLong},
		{"invalid_tenant", TenantContext{TenantID: 0}, CreateTodoRequest{Title: "ok"}, RespCodeInvalidTenant},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := ctrl.Create(context.Background(), tc.tenant, tc.req)
			if resp.Code != tc.wantCode {
				t.Fatalf("expected code %d, got %d", tc.wantCode, resp.Code)
			}
			if resp.Data != nil {
				t.Fatalf("expected nil data on error, got %+v", resp.Data)
			}
		})
	}
}
