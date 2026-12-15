package todo

import (
	"context"
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
)

// MysqlTodoRepository MySQL 持久化实现，对应 S03/S04。
type MysqlTodoRepository struct {
	db *sql.DB
}

// NewMysqlTodoRepository 创建 MySQL 仓储。
func NewMysqlTodoRepository(db *sql.DB) *MysqlTodoRepository {
	return &MysqlTodoRepository{db: db}
}

// Insert 写入 biz_todo_item；唯一键冲突返回 ErrDuplicateKey。
func (r *MysqlTodoRepository) Insert(ctx context.Context, entity *TodoItem) (int64, error) {
	const insertSQL = `INSERT INTO biz_todo_item
	(tenant_id, user_id, item_name, description, status, client_request_id, is_deleted, gmt_create, gmt_modified)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, insertSQL,
		entity.TenantID, entity.UserID, entity.ItemName, entity.Description,
		entity.Status, entity.ClientRequestID, entity.IsDeleted, entity.GmtCreate, entity.GmtModified)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return 0, ErrDuplicateKey
		}
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

// SelectByUserAndRequestId 按幂等键查询记录，均使用参数化占位符防注入。
func (r *MysqlTodoRepository) SelectByUserAndRequestId(ctx context.Context, tenantID, userID, clientRequestID string) (*TodoItem, error) {
	const selectSQL = `SELECT id, tenant_id, user_id, item_name, description, status, client_request_id, is_deleted, gmt_create, gmt_modified
	FROM biz_todo_item
	WHERE tenant_id = ? AND user_id = ? AND client_request_id = ? AND is_deleted = 0`
	entity := &TodoItem{}
	err := r.db.QueryRowContext(ctx, selectSQL, tenantID, userID, clientRequestID).Scan(
		&entity.ID, &entity.TenantID, &entity.UserID, &entity.ItemName, &entity.Description,
		&entity.Status, &entity.ClientRequestID, &entity.IsDeleted, &entity.GmtCreate, &entity.GmtModified)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return entity, nil
}
