package todo

import "context"

// TodoItemRepository 待办事项数据访问接口（系分 6.2：以接口抽象隔离 database/sql 实现，便于替换与测试替身注入）。
type TodoItemRepository interface {
	// Insert 插入一条待办事项并返回自增主键 id。
	// 实现必须使用参数化 SQL（R04：禁止字符串拼接）。
	Insert(ctx context.Context, item TodoItem) (int64, error)
}
