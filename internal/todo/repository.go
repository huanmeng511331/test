package todo

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

// TodoItemRepository 待办事项仓储接口。
type TodoItemRepository interface {
	InsertWithTransaction(ctx context.Context, entity TodoItem) (int64, error)
}

const insertTodoItemSQL = `INSERT INTO todo_item
    (tenant_id, item_name, item_desc, creator_id, is_deleted, gmt_create, gmt_modified)
    VALUES (?, ?, ?, ?, ?, ?, ?)`

// MySQLTodoItemRepository MySQL 仓储实现，单条 INSERT 使用事务保证原子性。
type MySQLTodoItemRepository struct {
	db *sql.DB
}

// NewMySQLTodoItemRepository 构造 MySQL 仓储。
func NewMySQLTodoItemRepository(db *sql.DB) *MySQLTodoItemRepository {
	return &MySQLTodoItemRepository{db: db}
}

// InsertWithTransaction 事务内写入一条待办事项并返回自增主键。
func (r *MySQLTodoItemRepository) InsertWithTransaction(ctx context.Context, entity TodoItem) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	result, err := tx.ExecContext(ctx, insertTodoItemSQL,
		entity.TenantID,
		entity.ItemName,
		entity.ItemDesc,
		entity.CreatorID,
		entity.IsDeleted,
		entity.GmtCreate.Format(timeLayout),
		entity.GmtModified.Format(timeLayout),
	)
	if err != nil {
		return 0, fmt.Errorf("insert todo_item: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rows affected: %w", err)
	}
	if rows != 1 {
		return 0, fmt.Errorf("insert todo_item affected %d rows", rows)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}
	return id, nil
}

// MemoryTodoItemRepository 内存仓储实现，用于本地运行与测试。
type MemoryTodoItemRepository struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]TodoItem
}

// NewMemoryTodoItemRepository 构造内存仓储。
func NewMemoryTodoItemRepository() *MemoryTodoItemRepository {
	return &MemoryTodoItemRepository{nextID: 1, items: make(map[int64]TodoItem)}
}

// InsertWithTransaction 写入一条待办事项并返回自增主键。
func (r *MemoryTodoItemRepository) InsertWithTransaction(ctx context.Context, entity TodoItem) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("insert todo_item: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	entity.ID = r.nextID
	r.nextID++
	r.items[entity.ID] = entity
	return entity.ID, nil
}
