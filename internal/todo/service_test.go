package todo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func newSUT() *TodoServiceImpl {
	return NewTodoServiceImpl(NewMemoryTodoRepository())
}

func TestCreateTodo_ValidRequest(t *testing.T) {
	sut := newSUT()
	identity := Identity{UserID: 10, TenantID: 20}
	desc := "  汇总本周项目进展  "
	resp, err := sut.CreateTodo(context.Background(), identity, CreateTodoRequest{ItemName: "  整理周报 ", ItemDesc: &desc})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != 1 || resp.ItemName != "整理周报" || resp.ItemDesc == nil || *resp.ItemDesc != "汇总本周项目进展" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
	if resp.Status != StatusTodo || resp.GmtCreate == "" {
		t.Fatalf("unexpected status/time: %+v", resp)
	}
}

func TestCreateTodo_EmptyName(t *testing.T) {
	_, err := newSUT().CreateTodo(context.Background(), Identity{1, 1}, CreateTodoRequest{ItemName: "   "})
	assertBizCode(t, err, CodeTodo001)
}

func TestCreateTodo_NameTooLong(t *testing.T) {
	_, err := newSUT().CreateTodo(context.Background(), Identity{1, 1}, CreateTodoRequest{ItemName: strings.Repeat("名", 101)})
	assertBizCode(t, err, CodeTodo001)
}

func TestCreateTodo_DescTooLong(t *testing.T) {
	long := strings.Repeat("d", 1001)
	_, err := newSUT().CreateTodo(context.Background(), Identity{1, 1}, CreateTodoRequest{ItemName: "ok", ItemDesc: &long})
	assertBizCode(t, err, CodeTodo002)
}

func TestCreateTodo_EmptyDescNormalized(t *testing.T) {
	desc := "   "
	resp, err := newSUT().CreateTodo(context.Background(), Identity{1, 1}, CreateTodoRequest{ItemName: "ok", ItemDesc: &desc})
	if err != nil || resp.ItemDesc != nil {
		t.Fatalf("expected nil desc, got %+v err=%v", resp, err)
	}
}

func TestCreateTodo_RepoError(t *testing.T) {
	sut := NewTodoServiceImpl(&failingRepo{})
	_, err := sut.CreateTodo(context.Background(), Identity{1, 1}, CreateTodoRequest{ItemName: "ok"})
	assertBizCode(t, err, CodeTodo004)
}

func TestGetTodo_SuccessAndTenantIsolation(t *testing.T) {
	sut := newSUT()
	ctx := context.Background()
	created, err := sut.CreateTodo(ctx, Identity{UserID: 1, TenantID: 100}, CreateTodoRequest{ItemName: "a"})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	got, err := sut.GetTodo(ctx, Identity{UserID: 1, TenantID: 100}, GetTodoRequest{ID: created.ID})
	if err != nil || got.ID != created.ID {
		t.Fatalf("get failed: %+v err=%v", got, err)
	}
	_, err = sut.GetTodo(ctx, Identity{UserID: 1, TenantID: 200}, GetTodoRequest{ID: created.ID})
	assertBizCode(t, err, CodeTodo003)
}

func TestGetTodo_InvalidID(t *testing.T) {
	_, err := newSUT().GetTodo(context.Background(), Identity{1, 1}, GetTodoRequest{ID: 0})
	assertBizCode(t, err, CodeTodo003)
}

func TestParseIdentity_Missing(t *testing.T) {
	_, err := ParseIdentity(map[string][]string{})
	assertBizCode(t, err, CodeSupport001)
}

func TestCreateTodo_GmtCreateFixedEast8(t *testing.T) {
	sut := newSUT()
	sut.now = func() time.Time { return time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC) }
	resp, err := sut.CreateTodo(context.Background(), Identity{UserID: 10, TenantID: 20}, CreateTodoRequest{ItemName: "ok"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.GmtCreate != "2026-12-15 10:00:00" {
		t.Fatalf("want gmtCreate 2026-12-15 10:00:00, got %s", resp.GmtCreate)
	}
}

func TestCreateTodo_InvalidIdentity(t *testing.T) {
	_, err := newSUT().CreateTodo(context.Background(), Identity{UserID: 0, TenantID: 20}, CreateTodoRequest{ItemName: "ok"})
	assertBizCode(t, err, CodeSupport001)
	_, err = newSUT().CreateTodo(context.Background(), Identity{UserID: 10, TenantID: 0}, CreateTodoRequest{ItemName: "ok"})
	assertBizCode(t, err, CodeSupport001)
}

func TestGetTodo_UserIsolation(t *testing.T) {
	sut := newSUT()
	ctx := context.Background()
	created, err := sut.CreateTodo(ctx, Identity{UserID: 1, TenantID: 100}, CreateTodoRequest{ItemName: "a"})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	_, err = sut.GetTodo(ctx, Identity{UserID: 2, TenantID: 100}, GetTodoRequest{ID: created.ID})
	assertBizCode(t, err, CodeTodo003)
}

func TestCreateTodo_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := newSUT().CreateTodo(ctx, Identity{UserID: 1, TenantID: 1}, CreateTodoRequest{ItemName: "ok"})
	assertBizCode(t, err, CodeTodo004)
}

func assertBizCode(t *testing.T, err error, want string) {
	t.Helper()
	var bizErr *BizError
	if !errors.As(err, &bizErr) || bizErr.Code != want {
		t.Fatalf("want code %s, got %v", want, err)
	}
}

type failingRepo struct{}

func (f *failingRepo) Insert(context.Context, TodoItem) (int64, error) {
	return 0, errors.New("db down")
}

func (f *failingRepo) SelectByID(context.Context, Identity, int64) (TodoItem, bool, error) {
	return TodoItem{}, false, errors.New("db down")
}
