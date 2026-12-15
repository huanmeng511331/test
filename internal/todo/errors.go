package todo

import "fmt"

// 错误码定义，格式 TODO_{SEQ}。
const (
	CodeOK      = "OK"
	CodeTodo000 = "TODO_000"
	CodeTodo001 = "TODO_001"
	CodeTodo002 = "TODO_002"
	CodeTodo003 = "TODO_003"
	CodeTodo004 = "TODO_004"
	CodeTodo005 = "TODO_005"
	CodeTodo006 = "TODO_006"
)

// 提示信息定义。
const (
	MsgSuccess = "SUCCESS"
	MsgTodo000 = "参数非法"
	MsgTodo001 = "事项名称不能为空"
	MsgTodo002 = "事项名称长度须为 1~64 字符"
	MsgTodo003 = "事项描述长度须不超过 512 字符"
	MsgTodo004 = "未登录或登录态失效"
	MsgTodo005 = "重复提交冲突"
	MsgTodo006 = "创建待办事项失败"
)

// BizError 带业务错误码的自定义异常。
type BizError struct {
	Code string
	Msg  string
}

func (e *BizError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

// NewBizError 构造业务异常。
func NewBizError(code, msg string) *BizError {
	return &BizError{Code: code, Msg: msg}
}
