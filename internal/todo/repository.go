package todo

import (
	"context"
	"errors"
	"sync"
)

// MaxMemoryItems 内存仓储容量上限，防止长期运行无界增长。
const MaxMemoryItems = 100000

// TodoRepository 待办事项仓储接口。
type TodoRepository interface {
	Insert(ctx context.Context, record TodoItem) (int64, error)
	SelectByID(ctx context.Context, identity Identity, id int64) (TodoItem, bool, error)
}

// MemoryTodoRepository 内存仓储实现，默认存储实现（MySQL 实现按同接口替换）。
type MemoryTodoRepository struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]TodoItem
}

// NewMemoryTodoRepository 构造内存仓储。
func NewMemoryTodoRepository() *MemoryTodoRepository {
	return &MemoryTodoRepository{nextID: 1, items: make(map[int64]TodoItem)}
}

// Insert 写入一条待办事项并返回自增 ID。
func (r *MemoryTodoRepository) Insert(_ context.Context, record TodoItem) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.items) >= MaxMemoryItems {
		return 0, errors.New("memory repository capacity exceeded")
	}
	record.ID = r.nextID
	r.nextID++
	r.items[record.ID] = record
	return record.ID, nil
}

// SelectByID 按租户与主键查询未删除记录。
func (r *MemoryTodoRepository) SelectByID(_ context.Context, identity Identity, id int64) (TodoItem, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok || item.TenantID != identity.TenantID || item.UserID != identity.UserID || item.IsDeleted != DeleteFlagNo {
		return TodoItem{}, false, nil
	}
	return item, true, nil
}
