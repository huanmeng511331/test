package todo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"todo-service/internal/common"
)

type fakeRepo struct {
	inserted []TodoItemEntity
	nextID   int64
	err      error
}

func (f *fakeRepo) Insert(_ context.Context, entity TodoItemEntity) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.inserted = append(f.inserted, entity)
	return f.nextID, nil
}

type fakeSwitcher struct {
	enabled bool
}

func (f fakeSwitcher) CreateEnabled(_ int64) bool { return f.enabled }

func ctxWithUser(userID string) context.Context {
	return common.WithUserContext(context.Background(), common.UserContext{UserID: userID, TenantID: 7})
}

func TestCreateTodoSuccess(t *testing.T) {
	repo := &fakeRepo{nextID: 100001}
	svc := NewTodoService(repo, nil)
	fixed := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return fixed }

	resp, err := svc.CreateTodo(ctxWithUser("user-1"), CreateTodoRequest{
		Title:       "  提交周报  ",
		Description: "周五前提交",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != 100001 {
		t.Fatalf("got id %d want 100001", resp.ID)
	}
	if len(repo.inserted) != 1 {
		t.Fatalf("got %d inserts want 1", len(repo.inserted))
	}
	got := repo.inserted[0]
	if got.Title != "提交周报" || got.Description != "周五前提交" || got.CreatorID != "user-1" || got.TenantID != 7 {
		t.Fatalf("unexpected entity: %+v", got)
	}
	if got.IsDeleted != IsDeletedNo || !got.GmtCreate.Equal(fixed) || !got.GmtModified.Equal(fixed) {
		t.Fatalf("server fields not set: %+v", got)
	}
}

func TestCreateTodoRequiresLogin(t *testing.T) {
	repo := &fakeRepo{nextID: 1}
	svc := NewTodoService(repo, nil)

	_, err := svc.CreateTodo(context.Background(), CreateTodoRequest{Title: "x"})
	assertTodoCode(t, err, CodeUnauthorized)
	if len(repo.inserted) != 0 {
		t.Fatalf("should not insert when unauthorized")
	}
}

func TestCreateTodoSwitchClosed(t *testing.T) {
	repo := &fakeRepo{nextID: 1}
	svc := NewTodoService(repo, fakeSwitcher{enabled: false})

	_, err := svc.CreateTodo(ctxWithUser("u1"), CreateTodoRequest{Title: "x"})
	assertTodoCode(t, err, CodeFeatureClosed)
}

func TestCreateTodoTitleValidation(t *testing.T) {
	cases := []struct {
		name  string
		title string
	}{
		{name: "empty", title: ""},
		{name: "blank", title: "   \t\n "},
		{name: "too long", title: strings.Repeat("中", TitleMaxLen+1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{nextID: 1}
			svc := NewTodoService(repo, nil)
			_, err := svc.CreateTodo(ctxWithUser("u1"), CreateTodoRequest{Title: tc.title})
			assertTodoCode(t, err, CodeParamInvalid)
			if len(repo.inserted) != 0 {
				t.Fatalf("should not insert on invalid title")
			}
		})
	}
}

func TestCreateTodoTitleBoundary(t *testing.T) {
	repo := &fakeRepo{nextID: 5}
	svc := NewTodoService(repo, nil)
	title := strings.Repeat("中", TitleMaxLen)

	if _, err := svc.CreateTodo(ctxWithUser("u1"), CreateTodoRequest{Title: title}); err != nil {
		t.Fatalf("100 runes should pass: %v", err)
	}
}

func TestCreateTodoDescriptionValidation(t *testing.T) {
	repo := &fakeRepo{nextID: 1}
	svc := NewTodoService(repo, nil)

	_, err := svc.CreateTodo(ctxWithUser("u1"), CreateTodoRequest{
		Title:       "ok",
		Description: strings.Repeat("a", DescMaxLen+1),
	})
	assertTodoCode(t, err, CodeDescTooLong)

	if _, err := svc.CreateTodo(ctxWithUser("u1"), CreateTodoRequest{Title: "ok"}); err != nil {
		t.Fatalf("empty description should pass: %v", err)
	}
	if len(repo.inserted) != 1 || repo.inserted[0].Description != "" {
		t.Fatalf("description should default to empty string")
	}
}

func TestCreateTodoRepositoryFailure(t *testing.T) {
	repo := &fakeRepo{err: errors.New("db down")}
	svc := NewTodoService(repo, nil)

	_, err := svc.CreateTodo(ctxWithUser("u1"), CreateTodoRequest{Title: "ok"})
	assertTodoCode(t, err, CodeCreateFailed)
}

func TestCreateTodoNoDedup(t *testing.T) {
	repo := &fakeRepo{nextID: 9}
	svc := NewTodoService(repo, nil)
	ctx := ctxWithUser("u1")

	first, err := svc.CreateTodo(ctx, CreateTodoRequest{Title: "dup"})
	if err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	second, err := svc.CreateTodo(ctx, CreateTodoRequest{Title: "dup"})
	if err != nil {
		t.Fatalf("second create failed: %v", err)
	}
	if first.ID != 9 || second.ID != 9 || len(repo.inserted) != 2 {
		t.Fatalf("duplicates should be created independently")
	}
}

func assertTodoCode(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error code %s, got nil", want)
	}
	todoErr, ok := AsTodoError(err)
	if !ok {
		t.Fatalf("expected *TodoError, got %T", err)
	}
	if todoErr.Code != want {
		t.Fatalf("got code %s want %s", todoErr.Code, want)
	}
}
