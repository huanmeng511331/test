package todo

import "context"

// APIResponse W01 统一响应结构：{code, msg, data}，code 为 Integer，0 表示成功。
type APIResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data *CreateTodoData `json:"data"`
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
	resp, err := c.service.CreateTodo(ctx, tenant, req)
	if err != nil {
		if bizErr, ok := err.(*BizError); ok {
			return APIResponse{Code: respCodeOf(bizErr.Code), Msg: bizErr.Msg}
		}
		return APIResponse{Code: RespCodeSystemError, Msg: "系统异常，请稍后重试"}
	}
	return APIResponse{
		Code: RespCodeSuccess,
		Msg:  "SUCCESS",
		Data: &CreateTodoData{
			ID:          resp.ID,
			Title:       resp.Title,
			Description: resp.Description,
			GmtCreate:   resp.GmtCreate,
		},
	}
}

// ParamError 构造参数错误响应，供 HTTP 入口解析失败时使用。
func ParamError(msg string) APIResponse {
	if msg == "" {
		msg = "参数错误"
	}
	return APIResponse{Code: RespCodeInvalidParam, Msg: msg}
}
