package todo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// fakeTodoItemRepository 测试用仓储实现。
type fakeTodoItemRepository struct {
	inserted []TodoItem
	nextID   int64
	err      error
}

func (r *fakeTodoItemRepository) InsertWithTransaction(_ context.Context, entity TodoItem) (int64, error) {
	if r.err != nil {
		return 0, r.err
	}
	r.nextID++
	entity.ID = r.nextID
	r.inserted = append(r.inserted, entity)
	return r.nextID, nil
}

func newTestService(repo *fakeTodoItemRepository) (*TodoItemServiceImpl, context.Context) {
	service := NewTodoItemServiceImpl(repo)
	service.now = func() time.Time {
		return time.Date(2026, 12, 15, 10, 0, 0, 0, zoneCST)
	}
	ctx := WithIdentity(context.Background(), Identity{CreatorID: "emp001", TenantID: 7})
	return service, ctx
}

func TestTodoItemServiceImpl_CreateTodoItem(t *testing.T) {
	tests := []struct {
		name       string
		itemName   string
		itemDesc   string
		wantCode   string
		wantName   string
		wantInsert bool
	}{
		{name: "normal success", itemName: "提交周报", itemDesc: "周五前完成", wantCode: "", wantName: "提交周报", wantInsert: true},
		{name: "name trimmed", itemName: "  提交周报  ", itemDesc: "", wantCode: "", wantName: "提交周报", wantInsert: true},
		{name: "name empty", itemName: "   ", wantCode: CodeTodo001},
		{name: "name 64 chars", itemName: strings.Repeat("a", 64), wantCode: "", wantName: strings.Repeat("a", 64), wantInsert: true},
		{name: "name 65 chars", itemName: strings.Repeat("a", 65), wantCode: CodeTodo002},
		{name: "desc 512 chars", itemName: "ok", itemDesc: strings.Repeat("d", 512), wantCode: "", wantName: "ok", wantInsert: true},
		{name: "desc 513 chars", itemName: "ok", itemDesc: strings.Repeat("d", 513), wantCode: CodeTodo003},
		{name: "desc empty allowed", itemName: "ok", itemDesc: "", wantCode: "", wantName: "ok", wantInsert: true},
		{name: "chinese chars counted as runes", itemName: strings.Repeat("字", 64), wantCode: "", wantName: strings.Repeat("字", 64), wantInsert: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			repo := &fakeTodoItemRepository{}
			service, ctx := newTestService(repo)

			// Act
			result, err := service.CreateTodoItem(ctx, CreateTodoItemRequest{ItemName: tt.itemName, ItemDesc: tt.itemDesc})

			// Assert
			if tt.wantCode == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if result.ID != 1 {
					t.Errorf("id = %d, want 1", result.ID)
				}
				if result.ItemName != tt.wantName {
					t.Errorf("itemName = %q, want %q", result.ItemName, tt.wantName)
				}
				if result.GmtCreate != "2026-12-15 10:00:00" {
					t.Errorf("gmtCreate = %q", result.GmtCreate)
				}
				if utf8.RuneCountInString(tt.itemDesc) > MaxItemDescLen {
					t.Fatalf("test case desc exceeds limit unexpectedly")
				}
				if len(repo.inserted) != 1 || repo.inserted[0].ItemDesc != tt.itemDesc {
					t.Errorf("inserted desc = %q, want %q", repo.inserted[0].ItemDesc, tt.itemDesc)
				}
			} else {
				var bizErr *BizError
				if !errors.As(err, &bizErr) {
					t.Fatalf("err = %v, want BizError", err)
				}
				if bizErr.Code != tt.wantCode {
					t.Errorf("code = %s, want %s", bizErr.Code, tt.wantCode)
				}
			}
			if gotInsert := len(repo.inserted) > 0; gotInsert != tt.wantInsert {
				t.Errorf("inserted = %v, want %v", gotInsert, tt.wantInsert)
			}
		})
	}
}

func TestTodoItemServiceImpl_CreateTodoItem_IdentityAndFields(t *testing.T) {
	// Arrange
	repo := &fakeTodoItemRepository{}
	service, ctx := newTestService(repo)

	// Act
	_, err := service.CreateTodoItem(ctx, CreateTodoItemRequest{ItemName: "提交周报", ItemDesc: "周五前完成"})

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.inserted) != 1 {
		t.Fatalf("insert count = %d, want 1", len(repo.inserted))
	}
	got := repo.inserted[0]
	if got.TenantID != 7 || got.CreatorID != "emp001" {
		t.Errorf("identity = (%d, %s), want (7, emp001)", got.TenantID, got.CreatorID)
	}
	if got.IsDeleted != DefaultIsDeleted || got.ItemDesc != "周五前完成" {
		t.Errorf("unexpected entity: %+v", got)
	}
	if got.GmtCreate.Format(timeLayout) != got.GmtModified.Format(timeLayout) {
		t.Errorf("gmtCreate and gmtModified should equal")
	}
}

func TestTodoItemServiceImpl_CreateTodoItem_NoIdentity(t *testing.T) {
	// Arrange
	repo := &fakeTodoItemRepository{}
	service, _ := newTestService(repo)

	// Act
	_, err := service.CreateTodoItem(context.Background(), CreateTodoItemRequest{ItemName: "提交周报"})

	// Assert
	var bizErr *BizError
	if !errors.As(err, &bizErr) || bizErr.Code != CodeTodo004 {
		t.Fatalf("err = %v, want TODO_004", err)
	}
	if len(repo.inserted) != 0 {
		t.Errorf("should not insert when identity missing")
	}
}

func TestTodoItemServiceImpl_CreateTodoItem_RepositoryError(t *testing.T) {
	// Arrange
	repo := &fakeTodoItemRepository{err: errors.New("db down")}
	service, ctx := newTestService(repo)

	// Act
	_, err := service.CreateTodoItem(ctx, CreateTodoItemRequest{ItemName: "提交周报"})

	// Assert
	var bizErr *BizError
	if !errors.As(err, &bizErr) || bizErr.Code != CodeTodo006 {
		t.Fatalf("err = %v, want TODO_006", err)
	}
}

func TestTodoItemServiceImpl_CreateTodoItem_SwitchDisabled(t *testing.T) {
	// Arrange
	repo := &fakeTodoItemRepository{}
	service, ctx := newTestService(repo)
	service.SetCreateEnabled(false)

	// Act
	_, err := service.CreateTodoItem(ctx, CreateTodoItemRequest{ItemName: "提交周报"})

	// Assert
	var bizErr *BizError
	if !errors.As(err, &bizErr) || bizErr.Code != CodeTodo006 {
		t.Fatalf("err = %v, want TODO_006", err)
	}
	if len(repo.inserted) != 0 {
		t.Errorf("should not insert when switch disabled")
	}
}
