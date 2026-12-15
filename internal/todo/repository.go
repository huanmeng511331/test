package todo

import (
	"context"
	"database/sql"
	"fmt"
)

// Repository 待办事项数据访问接口。
type Repository interface {
	// Insert 写入一条待办事项记录并返回自增主键。
	Insert(ctx context.Context, item *TodoItemDO) (int64, error)
}

// MySQLRepository 基于 MySQL 的待办事项仓储实现。
type MySQLRepository struct {
	db *sql.DB
}

// NewMySQLRepository 创建 MySQL 仓储。
func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// insertSQL 使用参数化占位符，覆盖全部落库字段。
const insertSQL = `INSERT INTO todo_item
	(tenant_id, user_id, title, description, is_deleted, gmt_create, gmt_modified)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

// Insert 写入一条待办事项记录并返回自增主键。
func (r *MySQLRepository) Insert(ctx context.Context, item *TodoItemDO) (int64, error) {
	result, err := r.db.ExecContext(ctx, insertSQL,
		item.TenantID,
		item.UserID,
		item.Title,
		item.Description,
		item.IsDeleted,
		item.GmtCreate,
		item.GmtModified,
	)
	if err != nil {
		return 0, fmt.Errorf("insert todo_item: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("read affected rows: %w", err)
	}
	if affected != 1 {
		return 0, fmt.Errorf("insert todo_item affected %d rows, expected 1", affected)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read last insert id: %w", err)
	}
	return id, nil
}
