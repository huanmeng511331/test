package todo

import "fmt"

// 业务错误码（字符串标识），见系分 5.1.2 错误码表。
const (
	// CodeInvalidParam 通用参数错误码，见系分 5.1.3.1 异常场景（请求体为空或 JSON 解析失败）。
	CodeInvalidParam       = "TODO_000"
	CodeEmptyTitle         = "TODO_001"
	CodeTitleTooLong       = "TODO_002"
	CodeDescriptionTooLong = "TODO_003"
	CodeInvalidTenant      = "TODO_004"
	CodeSystemError        = "TODO_500"
)

// CodeSuccess 成功结果标识，用于日志与监控统计。
const CodeSuccess = "SUCCESS"

// 响应结果码（Integer），见系分 5.1.2「code Integer，0 表示成功」。
const (
	RespCodeSuccess            = 0
	RespCodeInvalidParam       = 10000
	RespCodeEmptyTitle         = 10001
	RespCodeTitleTooLong       = 10002
	RespCodeDescriptionTooLong = 10003
	RespCodeInvalidTenant      = 10004
	RespCodeSystemError        = 10500
)

// respCodeOf 将业务错误码字符串映射为响应结果码 Integer。
func respCodeOf(bizCode string) int {
	switch bizCode {
	case CodeInvalidParam:
		return RespCodeInvalidParam
	case CodeEmptyTitle:
		return RespCodeEmptyTitle
	case CodeTitleTooLong:
		return RespCodeTitleTooLong
	case CodeDescriptionTooLong:
		return RespCodeDescriptionTooLong
	case CodeInvalidTenant:
		return RespCodeInvalidTenant
	case CodeSystemError:
		return RespCodeSystemError
	default:
		return RespCodeSystemError
	}
}

// BizError 业务异常，携带错误码与用户可读提示。
type BizError struct {
	Code string
	Msg  string
}

// Error 实现 error 接口。
func (e *BizError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

func newBizError(code string, msg string) *BizError {
	return &BizError{Code: code, Msg: msg}
}
