package todo

import (
	"context"
	"database/sql"
	"fmt"
)

// TodoRepository persists todo_item rows.
type TodoRepository interface {
	Insert(ctx context.Context, entity TodoItemEntity) (int64, error)
}

// MySQLTodoRepository is the MySQL backed implementation of TodoRepository.
type MySQLTodoRepository struct {
	db *sql.DB
}

// NewMySQLTodoRepository builds a MySQL repository.
func NewMySQLTodoRepository(db *sql.DB) *MySQLTodoRepository {
	return &MySQLTodoRepository{db: db}
}

const insertTodoItemSQL = `INSERT INTO todo_item
	(tenant_id, title, description, creator_id, is_deleted, gmt_create, gmt_modified)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

// Insert writes a single todo_item row with bound parameters and returns the
// auto-increment primary key.
func (r *MySQLTodoRepository) Insert(ctx context.Context, entity TodoItemEntity) (int64, error) {
	result, err := r.db.ExecContext(ctx, insertTodoItemSQL,
		entity.TenantID,
		entity.Title,
		entity.Description,
		entity.CreatorID,
		entity.IsDeleted,
		entity.GmtCreate,
		entity.GmtModified,
	)
	if err != nil {
		return 0, fmt.Errorf("insert todo_item: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read todo_item id: %w", err)
	}
	return id, nil
}
