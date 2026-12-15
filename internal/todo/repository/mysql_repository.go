package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"

	"todo-service/internal/todo/model"
)

const (
	selectByTenantAndRequestSQL = `SELECT id, tenant_id, request_id, title, description, status, create_by, is_deleted, gmt_create, gmt_modified
		FROM todo_item
		WHERE tenant_id = ? AND request_id = ? AND is_deleted = 0
		LIMIT 1`

	insertTodoSQL = `INSERT INTO todo_item (tenant_id, request_id, title, description, status, create_by, is_deleted, gmt_create, gmt_modified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	mysqlDuplicateEntryCode = 1062
)

// mysqlTodoRepository 基于 MySQL 的待办仓储实现。
type mysqlTodoRepository struct {
	db *sql.DB
}

// NewMySQLTodoRepository 创建 MySQL 待办仓储。
func NewMySQLTodoRepository(db *sql.DB) TodoRepository {
	return &mysqlTodoRepository{db: db}
}

// FindByTenantAndRequestID 按租户与请求标识查询待办记录。
func (r *mysqlTodoRepository) FindByTenantAndRequestID(ctx context.Context, tenantID int64, requestID string) (*model.TodoItem, error) {
	var item model.TodoItem
	err := r.db.QueryRowContext(ctx, selectByTenantAndRequestSQL, tenantID, requestID).Scan(
		&item.ID,
		&item.TenantID,
		&item.RequestID,
		&item.Title,
		&item.Description,
		&item.Status,
		&item.CreateBy,
		&item.IsDeleted,
		&item.GmtCreate,
		&item.GmtModified,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query todo by tenant and requestId failed: %w", err)
	}
	return &item, nil
}

// Insert 插入待办记录。
func (r *mysqlTodoRepository) Insert(ctx context.Context, item *model.TodoItem) (int64, error) {
	res, err := r.db.ExecContext(ctx, insertTodoSQL,
		item.TenantID,
		item.RequestID,
		item.Title,
		item.Description,
		item.Status,
		item.CreateBy,
		item.IsDeleted,
		item.GmtCreate,
		item.GmtModified,
	)
	if err != nil {
		var mysqlErr *mysqldriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntryCode {
			return 0, ErrDuplicateKey
		}
		return 0, fmt.Errorf("insert todo failed: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get inserted id failed: %w", err)
	}
	return id, nil
}

// NewTodoItem 构造待办记录，统一填充状态与归属字段。
func NewTodoItem(tenantID int64, userID string, requestID string, title string, description string, now time.Time) *model.TodoItem {
	return &model.TodoItem{
		TenantID:    tenantID,
		RequestID:   requestID,
		Title:       title,
		Description: description,
		Status:      model.StatusTodo,
		CreateBy:    userID,
		IsDeleted:   model.NotDeleted,
		GmtCreate:   now,
		GmtModified: now,
	}
}
