package todo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
)

// Repository 待办事项持久层接口，隔离存储实现。
type Repository interface {
	Insert(ctx context.Context, todo *Todo) (int64, error)
}

// insertTodoSQL 参数化 INSERT 语句，字段与 todo_item 表一一对应。
const insertTodoSQL = `INSERT INTO todo_item (tenant_id, title, description, gmt_create, gmt_modified) VALUES (?, ?, ?, ?, ?)`

// MySQLRepository 基于 database/sql 的 MySQL 持久层实现，见系分 5.1.3.1。
type MySQLRepository struct {
	db *sql.DB
}

// NewMySQLRepository 创建 MySQL 仓储，db 必须由调用方注册驱动后通过 sql.Open 构造。
func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// Insert 参数化写入一条待办记录并返回自增主键。
func (r *MySQLRepository) Insert(ctx context.Context, todo *Todo) (int64, error) {
	if todo == nil {
		return 0, errors.New("todo is nil")
	}
	if r.db == nil {
		return 0, errors.New("mysql db is nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	result, err := r.db.ExecContext(ctx, insertTodoSQL,
		todo.TenantID, todo.Title, todo.Description, todo.GmtCreate, todo.GmtModified)
	if err != nil {
		return 0, fmt.Errorf("insert todo_item: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}
	todo.ID = id
	return id, nil
}

// MemoryRepository 进程内仓储实现，供无数据库环境与单测使用。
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
func (r *MemoryRepository) Insert(ctx context.Context, todo *Todo) (int64, error) {
	if todo == nil {
		return 0, errors.New("todo is nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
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
