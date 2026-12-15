package todo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type stubRepo struct {
	inserted *Todo
	id       int64
	err      error
}

func (r *stubRepo) Insert(_ context.Context, todo *Todo) (int64, error) {
	if r.err != nil {
		return 0, r.err
	}
	r.inserted = todo
	return r.id, nil
}

func fixedNow() time.Time {
	return time.Date(2026, 12, 15, 10, 0, 0, 0, time.Local)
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

func TestCreateTodoSuccess(t *testing.T) {
	repo := &stubRepo{id: 1001}
	svc := NewTodoService(repo, fixedNow)

	resp, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{
		Title:       "  整理周报  ",
		Description: "汇总本周进展与下周计划",
	})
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
}

func TestCreateTodoEmptyTitle(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{Title: "   "})
	assertBizCode(t, err, CodeEmptyTitle)
}

func TestCreateTodoTitleTooLong(t *testing.T) {
	svc := NewTodoService(&stubRepo{}, fixedNow)
	_, err := svc.CreateTodo(context.Background(), TenantContext{TenantID: 7},
		CreateTodoRequest{Title: strings.Repeat("a", MaxTitleLength+1)})
	assertBizCode(t, err, CodeTitleTooLong)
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

func TestCreateTodoRepositoryFailure(t *testing.T) {
	repo := &stubRepo{err: errors.New("db timeout")}
	svc := NewTodoService(repo, fixedNow)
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
	if resp.Code != RespCodeSuccess {
		t.Fatalf("expected success code, got %v", resp.Code)
	}
	data, ok := resp.Data.(CreateTodoData)
	if !ok {
		t.Fatalf("expected CreateTodoData, got %T", resp.Data)
	}
	if data.ID != 1 || data.Title != "整理周报" || data.GmtCreate != "2026-12-15 10:00:00" {
		t.Fatalf("unexpected data %+v", data)
	}

	bad := ctrl.Create(context.Background(), TenantContext{TenantID: 7}, CreateTodoRequest{})
	if bad.Code != CodeEmptyTitle {
		t.Fatalf("expected %s, got %v", CodeEmptyTitle, bad.Code)
	}
}
