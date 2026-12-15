package todo

import "context"

// RespCodeSuccess 成功结果码，见系分 5.1.2 响应示例 code=0。
const RespCodeSuccess = 0

// APIResponse W01 统一响应结构：{code, msg, data}。
type APIResponse struct {
	Code interface{} `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// CreateTodoData W01 出参 data 结构。
type CreateTodoData struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	GmtCreate   string `json:"gmtCreate"`
}

// TodoController W01 新增待办事项接口控制器。
type TodoController struct {
	service TodoService
}

// NewTodoController 创建控制器。
func NewTodoController(service TodoService) *TodoController {
	return &TodoController{service: service}
}

// Create 对应 POST /api/todo/create，接收请求体并返回统一响应。
func (c *TodoController) Create(ctx context.Context, tenant TenantContext, req CreateTodoRequest) APIResponse {
	if req.Title == "" && req.Description == "" {
		return APIResponse{Code: CodeEmptyTitle, Msg: "事项名称不能为空"}
	}
	resp, err := c.service.CreateTodo(ctx, tenant, req)
	if err != nil {
		if bizErr, ok := err.(*BizError); ok {
			return APIResponse{Code: bizErr.Code, Msg: bizErr.Msg}
		}
		return APIResponse{Code: CodeSystemError, Msg: "系统异常，请稍后重试"}
	}
	return APIResponse{
		Code: RespCodeSuccess,
		Msg:  "SUCCESS",
		Data: CreateTodoData{
			ID:          resp.ID,
			Title:       resp.Title,
			Description: resp.Description,
			GmtCreate:   resp.GmtCreate,
		},
	}
}
