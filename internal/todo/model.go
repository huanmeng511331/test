package todo

import "time"

// TodoItem 待办事项数据对象，对应表 todo_item。
type TodoItem struct {
	ID          int64
	TenantID    int64
	ItemName    string
	ItemDesc    string
	CreatorID   string
	IsDeleted   int
	GmtCreate   time.Time
	GmtModified time.Time
}

// CreateTodoItemRequest 新增待办事项入参。
type CreateTodoItemRequest struct {
	ItemName string
	ItemDesc string
}

// CreateTodoItemResult 新增待办事项出参。
type CreateTodoItemResult struct {
	ID        int64  `json:"id"`
	ItemName  string `json:"itemName"`
	GmtCreate string `json:"gmtCreate"`
}

// Result 统一接口响应结构 {code, msg, data}。
type Result struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}
