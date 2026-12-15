package todo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// TodoRepository 待办事项数据访问接口。
type TodoRepository interface {
	Insert(ctx context.Context, item *TodoItem) (int64, error)
}

type mysqlTodoRepository struct {
	db *sql.DB
}

// NewMySQLTodoRepository 创建基于 MySQL 的待办事项数据访问实现。
func NewMySQLTodoRepository(db *sql.DB) TodoRepository {
	return &mysqlTodoRepository{db: db}
}

const insertTodoItemSQL = `INSERT INTO todo_item
	(tenant_id, title, description, creator_id, status, is_deleted, request_id, gmt_create, gmt_modified)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

// Insert 写入一条待办记录并返回自增主键。
func (r *mysqlTodoRepository) Insert(ctx context.Context, item *TodoItem) (int64, error) {
	if item == nil {
		return 0, errors.New("todo item is nil")
	}
	result, err := r.db.ExecContext(ctx, insertTodoItemSQL,
		item.TenantID,
		item.Title,
		item.Description,
		item.CreatorID,
		item.Status,
		item.IsDeleted,
		item.RequestID,
		item.GmtCreate,
		item.GmtModified,
	)
	if err != nil {
		return 0, fmt.Errorf("exec insert todo_item: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read last insert id: %w", err)
	}
	return id, nil
}
