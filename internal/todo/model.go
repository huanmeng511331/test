package todo

// TodoItem 待办事项数据对象，对应表 todo_item。
type TodoItem struct {
	ID          int64
	TenantID    int64
	UserID      int64
	ItemName    string
	ItemDesc    *string
	Status      int
	IsDeleted   int
	GmtCreate   string
	GmtModified string
}

// CreateTodoRequest 新增待办事项入参。
type CreateTodoRequest struct {
	ItemName string
	ItemDesc *string
}

// CreateTodoResponse 新增待办事项出参。
type CreateTodoResponse struct {
	ID        int64   `json:"id"`
	ItemName  string  `json:"itemName"`
	ItemDesc  *string `json:"itemDesc"`
	Status    int     `json:"status"`
	GmtCreate string  `json:"gmtCreate"`
}

// GetTodoRequest 按 ID 查询待办事项入参。
type GetTodoRequest struct {
	ID int64
}

// GetTodoResponse 按 ID 查询待办事项出参。
type GetTodoResponse struct {
	ID        int64   `json:"id"`
	ItemName  string  `json:"itemName"`
	ItemDesc  *string `json:"itemDesc"`
	Status    int     `json:"status"`
	GmtCreate string  `json:"gmtCreate"`
}

// Result 统一接口响应结构 {code, msg, data}。
type Result struct {
	Code string      `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// Identity 身份与租户上下文，来自受信网关头。
type Identity struct {
	UserID   int64
	TenantID int64
}
