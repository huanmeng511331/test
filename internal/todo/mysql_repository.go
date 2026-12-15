package todo

import (
	"context"
	"database/sql"
	"fmt"
)

// insertTodoItemSQL 新增待办事项 SQL（R04：一律参数化占位符，禁止字符串拼接）。
const insertTodoItemSQL = "INSERT INTO todo_item (title, description, creator_id, gmt_create, gmt_modified) VALUES (?, ?, ?, ?, ?)"

// MySQLTodoItemRepository TodoItemRepository 的 database/sql + MySQL 实现（系分 5.1.4 数据访问选型①）。
type MySQLTodoItemRepository struct {
	db *sql.DB
}

// NewMySQLTodoItemRepository 构造 MySQL 仓储实现。
// db 须已完成驱动注册（进程入口以空导入 github.com/go-sql-driver/mysql）并配置连接池上限（系分 6.3）。
func NewMySQLTodoItemRepository(db *sql.DB) TodoItemRepository {
	return &MySQLTodoItemRepository{db: db}
}

// Insert 插入待办事项记录：单语句 INSERT，原子性由 InnoDB 保证，无跨表事务（系分 5.1.3）。
func (r *MySQLTodoItemRepository) Insert(ctx context.Context, item TodoItem) (int64, error) {
	result, err := r.db.ExecContext(ctx, insertTodoItemSQL,
		item.Title, item.Description, item.CreatorID, item.GmtCreate, item.GmtModified)
	if err != nil {
		return 0, fmt.Errorf("insert todo_item: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read todo_item last insert id: %w", err)
	}
	return id, nil
}
