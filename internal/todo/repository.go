package todo

import (
	"context"
	"fmt"
	"sync"
)

// Repository 待办事项持久层接口，隔离存储实现。
type Repository interface {
	Insert(ctx context.Context, todo *Todo) (int64, error)
}

// MemoryRepository 进程内仓储实现，供无数据库环境与单测使用。
// 生产环境替换为基于参数化 INSERT 的 MySQL 实现。
type MemoryRepository struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]Todo
}

// NewMemoryRepository 创建内存仓储。
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1, items: make(map[int64]Todo)}
}

// Insert 写入一条待办记录并返回主键。
func (r *MemoryRepository) Insert(_ context.Context, todo *Todo) (int64, error) {
	if todo == nil {
		return 0, fmt.Errorf("todo is nil")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.nextID
	r.nextID++
	stored := *todo
	stored.ID = id
	r.items[id] = stored
	todo.ID = id
	return id, nil
}

// FindByID 按主键查询，供测试断言写入内容。
func (r *MemoryRepository) FindByID(id int64) (Todo, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	return item, ok
}
