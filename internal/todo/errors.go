package todo

import "fmt"

// 接口结果码与错误码，对应系分文档 5.1.2 W01。
const (
	ResultOK = "OK"

	CodeTitleEmpty         = "TODO_001"
	CodeUnauthenticated    = "TODO_002"
	CodeTitleTooLong       = "TODO_003"
	CodeDescriptionTooLong = "TODO_004"
	CodeNoPermission       = "TODO_005"
	CodeFeatureDisabled    = "TODO_006"
	CodeMethodNotAllowed   = "TODO_007"
	CodeInternalError      = "TODO_999"
)

// BizError 带业务错误码的错误，错误码直接映射到接口 result 字段。
type BizError struct {
	Code    string
	Message string
	Cause   error
}

// Error 返回错误码与提示信息。
func (e *BizError) Error() string {
	if e.Cause == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
}

// Unwrap 支持 errors.Is/As 追溯底层原因。
func (e *BizError) Unwrap() error {
	return e.Cause
}

// errorMessages 将错误码映射为对外提示信息（错误码不直接作为提示语）。
var errorMessages = map[string]string{
	CodeTitleEmpty:         "事项名称不能为空",
	CodeUnauthenticated:    "未登录或登录态失效",
	CodeTitleTooLong:       "事项名称长度超限",
	CodeDescriptionTooLong: "事项描述长度超限",
	CodeNoPermission:       "无待办创建权限",
	CodeFeatureDisabled:    "功能暂不可用",
	CodeMethodNotAllowed:   "请求方法不支持",
	CodeInternalError:      "系统内部错误",
}

// newBizError 构造业务错误。
func newBizError(code string, cause error) *BizError {
	return &BizError{Code: code, Message: errorMessages[code], Cause: cause}
}
