package todo

import "net/http"

// 错误码遵循系分 5.0 全局约定：{MODULE}_{SEQ}，待办事项模块前缀 TODO_、序号 3 位。
// 说明：本项目（系分）对错误码格式的约定优先于通用规约的 5 位 A/B/C 格式。
const (
	// CodeOK 成功固定 code。
	CodeOK = "OK"
	// CodeTitleInvalid 名称缺失（空白）或超过 128 字符（TODO_001，HTTP 400，R01）。
	CodeTitleInvalid = "TODO_001"
	// CodeDescTooLong 描述超过 2048 字符（TODO_002，HTTP 400，R02）。
	CodeDescTooLong = "TODO_002"
	// CodeUnauthorized 未登录或登录态失效（TODO_003，HTTP 401，R03）。
	CodeUnauthorized = "TODO_003"
	// CodeBadRequest 请求体不合法或超过 64KB 上限（TODO_004，HTTP 400）。
	// 编码阶段补充：系分错误码表未覆盖“请求体无法解析/超限”场景，格式遵循 TODO_{SEQ}。
	CodeBadRequest = "TODO_004"
	// CodeMaintenance 创建入口开关关闭，系统维护中（TODO_998，HTTP 503）。
	// 编码阶段补充：承接系分 7.3 可应急开关的返回语义。
	CodeMaintenance = "TODO_998"
	// CodeInternalError 系统内部错误，数据库异常等（TODO_999，HTTP 500）。
	CodeInternalError = "TODO_999"
)

// 用户可读提示（系分 5.1.3 业务规则 R01/R02 与异常场景）。
const (
	msgTitleInvalid  = "事项名称必填且不超过128字符"
	msgDescTooLong   = "描述不超过2048字符"
	msgUnauthorized  = "未登录或登录态失效"
	msgBodyMalformed = "请求体不合法"
	msgBodyTooLarge  = "请求体超过64KB上限"
	msgMaintenance   = "系统维护中"
	msgInternalError = "系统繁忙，请稍后重试"
)

// BizError 业务错误：携带错误码与 HTTP 状态码，由 Handler 统一转换为 {code,msg,data} 出参。
// 规约 2.14：使用有业务含义的自定义异常，禁止直接抛 RuntimeException/Exception。
type BizError struct {
	Code   string
	Msg    string
	Status int
}

// Error 实现 error 接口。
func (e *BizError) Error() string { return e.Code + ": " + e.Msg }

// errTitleInvalid 构造名称不合法错误（R01，TODO_001）。
func errTitleInvalid() *BizError {
	return &BizError{Code: CodeTitleInvalid, Msg: msgTitleInvalid, Status: http.StatusBadRequest}
}

// errDescTooLong 构造描述超长错误（R02，TODO_002）。
func errDescTooLong() *BizError {
	return &BizError{Code: CodeDescTooLong, Msg: msgDescTooLong, Status: http.StatusBadRequest}
}

// errUnauthorized 构造登录态缺失错误（R03，TODO_003）。
func errUnauthorized() *BizError {
	return &BizError{Code: CodeUnauthorized, Msg: msgUnauthorized, Status: http.StatusUnauthorized}
}
