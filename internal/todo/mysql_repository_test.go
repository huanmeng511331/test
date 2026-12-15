package todo

import (
	"strings"
	"testing"
)

// ==================== R04 SQL 参数化守卫测试 ====================

func TestInsertTodoItemSQLShouldBeParameterized(t *testing.T) {
	// Arrange：系分 R04——SQL 一律参数化预编译，禁止字符串拼接
	wantSQL := "INSERT INTO todo_item (title, description, creator_id, gmt_create, gmt_modified) VALUES (?, ?, ?, ?, ?)"

	// Assert：语句形态固定、占位符数量与字段一一对应（5 个绑定参数）
	if insertTodoItemSQL != wantSQL {
		t.Errorf("insertTodoItemSQL = %q, want %q", insertTodoItemSQL, wantSQL)
	}
	if n := strings.Count(insertTodoItemSQL, "?"); n != 5 {
		t.Errorf("placeholder count = %d, want 5", n)
	}
	// 显式列名写入（不依赖 DB 默认值与隐式列序）
	for _, column := range []string{"title", "description", "creator_id", "gmt_create", "gmt_modified"} {
		if !strings.Contains(insertTodoItemSQL, column) {
			t.Errorf("insertTodoItemSQL should contain column %q", column)
		}
	}
}
