package todo

import "time"

const (
	// TitleMaxLen is the maximum rune length of the todo title.
	TitleMaxLen = 100
	// DescMaxLen is the maximum rune length of the todo description.
	DescMaxLen = 500
	// IsDeletedNo indicates the record is active.
	IsDeletedNo int8 = 0
	// IsDeletedYes indicates the record is logically deleted (reserved).
	IsDeletedYes int8 = 1
)

// TodoItemEntity maps one row of table todo_item.
type TodoItemEntity struct {
	ID          int64
	TenantID    int64
	Title       string
	Description string
	CreatorID   string
	IsDeleted   int8
	GmtCreate   time.Time
	GmtModified time.Time
}

// CreateTodoRequest is the JSON body of POST /api/todo/create.
type CreateTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// CreateTodoResponse is the business data returned on success.
type CreateTodoResponse struct {
	ID int64 `json:"id"`
}
