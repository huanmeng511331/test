package todo

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"unicode/utf8"
)

// 通信约定常量（系分 5.0/6.3）。
const (
	// maxRequestBodyBytes 请求体上限 64KB（系分 6.3 边界防护，防超大 payload）。
	maxRequestBodyBytes int64 = 64 << 10
	// timeLayout 出参时间格式 yyyy-MM-dd HH:mm:ss（系分 5.1.2 出参与前后端规约 4.3）。
	timeLayout = "2006-01-02 15:04:05"
	// msgSuccess 成功出参提示（系分 5.1.2 响应示例）。
	msgSuccess = "SUCCESS"
)

// AddItemHTTPRequest W01 新增待办事项入参（JSON Body）。
// 结构体仅声明 title/description：入参携带 creator 类字段一律忽略（R03，encoding/json 默认忽略未知字段）。
type AddItemHTTPRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// AddItemHTTPData W01 出参 data：记录标识与创建时间。
// 字段命名遵循系分 5.1.2 出参定义（数科网关 snake_case 约定）。
type AddItemHTTPData struct {
	ID        int64  `json:"id"`
	GmtCreate string `json:"gmt_create"`
}

// envelope 通用出参结构 {code, msg, data}（系分 5.0）：code 成功固定 OK；data 无数据时为空对象。
type envelope struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// TodoHandler 待办事项模块 HTTP 入口（系分 W01）。
type TodoHandler struct {
	service TodoItemService
	enabled func() bool // 创建入口开关（系分 7.3 todo.create.enabled），每次请求调用以支持秒级生效
	logger  *slog.Logger
}

// NewTodoHandler 构造待办事项 HTTP Handler。
// enabled 传 nil 时使用环境变量开关 CreateEnabled；logger 传 nil 时使用 slog.Default()。
func NewTodoHandler(service TodoItemService, enabled func() bool, logger *slog.Logger) *TodoHandler {
	if enabled == nil {
		enabled = CreateEnabled
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &TodoHandler{service: service, enabled: enabled, logger: logger}
}

// ServeHTTP 实现 http.Handler：单入口处理器，直接承载 W01 新增待办事项。
func (h *TodoHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.AddItem(w, r)
}

// AddItem 处理 POST /api/todo/item（系分 W01 新增待办事项）：
// 登录态（中间件已注入 creator）→ 请求体解析（64KB 上限）→ R01/R02 校验 → 调用 S01 → 统一出参。
func (h *TodoHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	// 可应急开关（系分 7.3）：关闭时创建入口返回“系统维护中”，页面只读提示，不影响进程健康。
	if !h.enabled() {
		writeJSON(w, http.StatusServiceUnavailable, CodeMaintenance, msgMaintenance, nil)
		return
	}
	// 登录态（R03）：creator_id 一律取中间件注入的登录用户标识；此处为防御兜底。
	creatorID, ok := creatorIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, CodeUnauthorized, msgUnauthorized, nil)
		return
	}
	// 请求体上限（系分 6.3：64KB）。
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req AddItemHTTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusBadRequest, CodeBadRequest, msgBodyTooLarge, nil)
		} else {
			writeJSON(w, http.StatusBadRequest, CodeBadRequest, msgBodyMalformed, nil)
		}
		return
	}
	// 参数校验（R01/R02，系分校验时机：Handler 入参校验，不满足时不落库）。
	title, err := normalizeTitle(req.Title)
	if err != nil {
		writeBizError(w, err)
		return
	}
	if err := validateDescription(req.Description); err != nil {
		writeBizError(w, err)
		return
	}
	// 调用业务服务（S01），注入登录用户作为 creator_id。
	result, err := h.service.AddItem(r.Context(), AddItemRequest{
		Title:       title,
		Description: req.Description,
		CreatorID:   creatorID,
	})
	if err != nil {
		var bizErr *BizError
		if errors.As(err, &bizErr) {
			writeBizError(w, bizErr)
			return
		}
		// 系统内部错误（TODO_999，系分 5.1.3 异常场景）：ERROR 日志含 traceId 与 title 长度，
		// 不打印 description 正文（系分 6.4.3.2 日志脱敏）。
		h.logger.Error("create todo item failed",
			"trace_id", traceIDFromContext(r.Context()),
			"title_len", utf8.RuneCountInString(title),
			"err", err)
		writeJSON(w, http.StatusInternalServerError, CodeInternalError, msgInternalError, nil)
		return
	}
	writeJSON(w, http.StatusOK, CodeOK, msgSuccess, AddItemHTTPData{
		ID:        result.ID,
		GmtCreate: result.GmtCreate.Format(timeLayout),
	})
}

// writeBizError 将业务错误写为统一出参；非业务错误兜底为 TODO_999。
func writeBizError(w http.ResponseWriter, err error) {
	var bizErr *BizError
	if !errors.As(err, &bizErr) {
		bizErr = &BizError{Code: CodeInternalError, Msg: msgInternalError, Status: http.StatusInternalServerError}
	}
	writeJSON(w, bizErr.Status, bizErr.Code, bizErr.Msg, nil)
}

// writeJSON 输出统一出参 {code, msg, data}；data 为 nil 时输出空对象（系分 5.0）。
func writeJSON(w http.ResponseWriter, status int, code, msg string, data any) {
	if data == nil {
		data = struct{}{}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// 记录业务 code 供访问日志输出结果码（系分 6.5）。
	if rec, ok := w.(*respRecorder); ok {
		rec.bizCode = code
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Code: code, Msg: msg, Data: data})
}
