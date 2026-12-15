package mysql

import (
	"context"
	"database/sql"
	"errors"

	gomysql "github.com/go-sql-driver/mysql"

	"aiwork/todo/internal/model"
	"aiwork/todo/internal/repo"
)

// MySQL 唯一键冲突错误码。
const mysqlDuplicateEntry = 1062

type taskRepo struct {
	db *sql.DB
}

// NewTodoTaskRepository 构造待办事项 MySQL 数据访问实现。
func NewTodoTaskRepository(db *sql.DB) repo.TodoTaskRepository {
	return &taskRepo{db: db}
}

// Insert 写入 todo_task 并回填自增 ID。
func (r *taskRepo) Insert(ctx context.Context, task *model.TodoTask) error {
	const query = `INSERT INTO todo_task (tenant_id, user_id, task_title, task_desc, status, request_id, is_deleted) VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := execContext(ctx, r.db, query, task.TenantID, task.UserID, task.TaskTitle, task.TaskDesc, task.Status, task.RequestID, task.IsDeleted)
	if err != nil {
		if isDuplicateKey(err) {
			return repo.ErrDuplicateKey
		}
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	task.ID = id
	return nil
}

type idemRepo struct {
	db *sql.DB
}

// NewTodoIdempotentRepository 构造幂等记录 MySQL 数据访问实现。
func NewTodoIdempotentRepository(db *sql.DB) repo.TodoIdempotentRepository {
	return &idemRepo{db: db}
}

// GetByIdempotentKey 查询幂等记录，未命中返回 repo.ErrNotFound。
func (r *idemRepo) GetByIdempotentKey(ctx context.Context, tenantID, userID int64, requestID string) (*model.TodoIdempotentRecord, error) {
	const query = `SELECT id, tenant_id, user_id, request_id, task_id FROM todo_idempotent WHERE tenant_id = ? AND user_id = ? AND request_id = ?`
	record := &model.TodoIdempotentRecord{}
	err := queryRowContext(ctx, r.db, query, tenantID, userID, requestID).Scan(&record.ID, &record.TenantID, &record.UserID, &record.RequestID, &record.TaskID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, repo.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return record, nil
}

// Insert 写入幂等记录，唯一键冲突返回 repo.ErrDuplicateKey。
func (r *idemRepo) Insert(ctx context.Context, record *model.TodoIdempotentRecord) error {
	const query = `INSERT INTO todo_idempotent (tenant_id, user_id, request_id, task_id) VALUES (?, ?, ?, ?)`
	result, err := execContext(ctx, r.db, query, record.TenantID, record.UserID, record.RequestID, record.TaskID)
	if err != nil {
		if isDuplicateKey(err) {
			return repo.ErrDuplicateKey
		}
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	record.ID = id
	return nil
}

type sqlTransactor struct {
	db *sql.DB
}

// NewTransactor 构造基于 sql.DB 的本地事务实现。
func NewTransactor(db *sql.DB) repo.Transactor {
	return &sqlTransactor{db: db}
}

// WithinTx 在本地事务内执行 fn，fn 返回错误时回滚。
func (t *sqlTransactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	err = fn(withTx(ctx, tx))
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func isDuplicateKey(err error) bool {
	var mysqlErr *gomysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry
}

