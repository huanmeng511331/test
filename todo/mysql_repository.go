package todo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
)

// 单次数据库调用超时与最大尝试次数（含首次），对应系分 6.1「连接超时 1s + 重试 1 次」。
const (
	dbOpTimeout   = time.Second
	dbMaxAttempts = 2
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
	var lastErr error
	for attempt := 0; attempt < dbMaxAttempts; attempt++ {
		id, err := r.insertOnce(ctx, entity)
		if err == nil || errors.Is(err, ErrDuplicateKey) {
			return id, err
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return 0, lastErr
}

func (r *MysqlTodoRepository) insertOnce(ctx context.Context, entity *TodoItem) (int64, error) {
	opCtx, cancel := withOpTimeout(ctx)
	defer cancel()
	const insertSQL = `INSERT INTO biz_todo_item
	(tenant_id, user_id, item_name, description, status, client_request_id, is_deleted, gmt_create, gmt_modified)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(opCtx, insertSQL,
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
	var lastErr error
	for attempt := 0; attempt < dbMaxAttempts; attempt++ {
		entity, err := r.selectOnce(ctx, tenantID, userID, clientRequestID)
		if err == nil {
			return entity, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return nil, lastErr
}

func (r *MysqlTodoRepository) selectOnce(ctx context.Context, tenantID, userID, clientRequestID string) (*TodoItem, error) {
	opCtx, cancel := withOpTimeout(ctx)
	defer cancel()
	// 幂等查询不按 is_deleted 过滤：唯一索引不含 is_deleted，保证「已存在即幂等返回」与索引语义一致（见评审 P2-8）。
	const selectSQL = `SELECT id, tenant_id, user_id, item_name, description, status, client_request_id, is_deleted, gmt_create, gmt_modified
	FROM biz_todo_item
	WHERE tenant_id = ? AND user_id = ? AND client_request_id = ?`
	entity := &TodoItem{}
	err := r.db.QueryRowContext(opCtx, selectSQL, tenantID, userID, clientRequestID).Scan(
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

// withOpTimeout 在上游未设置 deadline 时补充单次调用超时，避免 DB 抖动阻塞连接池。
func withOpTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, dbOpTimeout)
}
