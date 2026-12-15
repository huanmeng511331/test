package todo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeRepo struct {
	inserted *TodoItem
	id       int64
	err      error
	calls    int
}

func (f *fakeRepo) Insert(_ context.Context, item *TodoItem) (int64, error) {
	f.calls++
	if f.err != nil {
		return 0, f.err
	}
	f.inserted = item
	return f.id, nil
}

type fakeIdentity struct {
	identity Identity
	err      error
}

func (f fakeIdentity) GetIdentity(_ context.Context) (Identity, error) {
	return f.identity, f.err
}

func newTestService(repo *fakeRepo) *todoServiceImpl {
	svc := NewTodoService(repo, fakeIdentity{identity: Identity{TenantID: 7, CreatorID: "u-1"}}).(*todoServiceImpl)
	svc.now = func() time.Time { return time.Date(2026, 12, 15, 10, 20, 30, 0, time.UTC) }
	return svc
}

func TestCreateTodoSuccess(t *testing.T) {
	repo := &fakeRepo{id: 10001}
	svc := newTestService(repo)

	result, err := svc.CreateTodo(context.Background(), CreateTodoRequest{
		Title:       "  整理周报  ",
		Description: " 周五前汇总 ",
		RequestID:   "req-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != 10001 || result.Title != "整理周报" || result.Description != "周五前汇总" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Status != StatusPending {
		t.Fatalf("expected status 0, got %d", result.Status)
	}
	if repo.inserted == nil || repo.inserted.TenantID != 7 || repo.inserted.CreatorID != "u-1" {
		t.Fatalf("identity not filled: %+v", repo.inserted)
	}
	if repo.inserted.Status != StatusPending || repo.inserted.IsDeleted != NotDeleted {
		t.Fatalf("defaults not set: %+v", repo.inserted)
	}
	if !result.GmtCreate.Equal(time.Date(2026, 12, 15, 10, 20, 30, 0, time.UTC)) {
		t.Fatalf("unexpected create time: %v", result.GmtCreate)
	}
}

func TestCreateTodoValidation(t *testing.T) {
	cases := []struct {
		name string
		req  CreateTodoRequest
		code string
	}{
		{name: "empty title", req: CreateTodoRequest{Title: "  "}, code: CodeTitleEmpty},
		{name: "title too long", req: CreateTodoRequest{Title: strings.Repeat("a", TitleMaxLength+1)}, code: CodeTitleTooLong},
		{name: "description too long", req: CreateTodoRequest{Title: "ok", Description: strings.Repeat("a", DescriptionMaxLength+1)}, code: CodeDescriptionTooLong},
		{name: "request id too long", req: CreateTodoRequest{Title: "ok", RequestID: strings.Repeat("a", RequestIDMaxLength+1)}, code: CodeRequestIDTooLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{id: 1}
			svc := newTestService(repo)
			_, err := svc.CreateTodo(context.Background(), tc.req)
			var appErr *AppError
			if !errors.As(err, &appErr) || appErr.Code != tc.code {
				t.Fatalf("expected code %s, got %v", tc.code, err)
			}
			if repo.calls != 0 {
				t.Fatalf("repository must not be called on validation error")
			}
		})
	}
}

func TestCreateTodoIdentityMissing(t *testing.T) {
	repo := &fakeRepo{id: 1}
	svc := NewTodoService(repo, fakeIdentity{err: ErrIdentityMissing()}).(*todoServiceImpl)
	_, err := svc.CreateTodo(context.Background(), CreateTodoRequest{Title: "ok"})
	var appErr *AppError
	if !errors.As(err, &appErr) || appErr.Code != CodeIdentityMissing {
		t.Fatalf("expected TODO_006, got %v", err)
	}
	if repo.calls != 0 {
		t.Fatalf("repository must not be called without identity")
	}
}

func TestCreateTodoRepositoryFailure(t *testing.T) {
	repo := &fakeRepo{err: errors.New("db down")}
	svc := newTestService(repo)
	_, err := svc.CreateTodo(context.Background(), CreateTodoRequest{Title: "ok"})
	if err == nil {
		t.Fatalf("expected error")
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		t.Fatalf("repository error should stay internal, got %v", appErr)
	}
}

func TestCreateTodoInvalidGeneratedID(t *testing.T) {
	repo := &fakeRepo{id: 0}
	svc := newTestService(repo)
	if _, err := svc.CreateTodo(context.Background(), CreateTodoRequest{Title: "ok"}); err == nil {
		t.Fatalf("expected error for invalid id")
	}
}
