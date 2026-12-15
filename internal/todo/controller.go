package todo

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"todo-service/internal/common"
)

const (
	maxRequestBodyBytes = 64 * 1024
	// defaultRateLimitQPS is the per-user request rate limit (design 6.3).
	defaultRateLimitQPS   = 20
	defaultRateLimitBurst = 20
)

// Envelope is the unified oneapi response body {code, msg, data}.
type Envelope struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// TodoController exposes the todo HTTP endpoints.
type TodoController struct {
	svc     *TodoService
	logger  *slog.Logger
	metrics *Metrics
	limiter *userRateLimiter
}

// NewTodoController builds the controller with the default per-user rate limit.
func NewTodoController(svc *TodoService) *TodoController {
	return NewTodoControllerWithRateLimit(svc, defaultRateLimitQPS)
}

// NewTodoControllerWithRateLimit builds the controller with a custom per-user
// QPS limit (design 6.3). A non-positive qps disables rate limiting.
func NewTodoControllerWithRateLimit(svc *TodoService, qps float64) *TodoController {
	return &TodoController{
		svc:     svc,
		logger:  slog.Default(),
		metrics: NewMetrics(),
		limiter: newUserRateLimiter(qps, defaultRateLimitBurst),
	}
}

// Register mounts the todo routes on mux.
func (c *TodoController) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/todo/create", c.handleCreate)
	mux.Handle("/metrics", c.metrics.Handler())
}

func (c *TodoController) handleCreate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	traceID := resolveTraceID(r)
	user, loggedIn := common.UserFromContext(r.Context())
	var code string
	defer func() {
		if code == "" {
			return
		}
		elapsed := time.Since(start)
		c.metrics.Observe(code, elapsed)
		c.logger.Info("todo create request",
			"traceId", traceID,
			"interface", "/api/todo/create",
			"code", code,
			"durationMs", elapsed.Milliseconds(),
			"userId", maskUserID(user.UserID))
	}()

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		code = writeEnvelope(w, NewTodoError(CodeParamInvalid, "请求参数格式错误"), nil)
		return
	}

	if !loggedIn {
		code = writeEnvelope(w, NewTodoError(CodeUnauthorized, "未登录或登录态失效"), nil)
		return
	}

	if !c.limiter.allow(user.UserID) {
		code = writeEnvelope(w, NewTodoError(CodeCreateFailed, "请求过于频繁，请稍后重试"), nil)
		return
	}

	req, err := decodeCreateRequest(w, r)
	if err != nil {
		code = writeEnvelope(w, WrapTodoError(CodeParamInvalid, "请求参数格式错误", err), nil)
		return
	}

	resp, err := c.svc.CreateTodo(r.Context(), req)
	if err != nil {
		code = writeEnvelope(w, err, nil)
		return
	}
	code = writeEnvelope(w, nil, resp)
}

// decodeCreateRequest binds the JSON body. Empty body is treated as an empty
// request so that title validation returns TODO_001. Trailing data after the
// first JSON value is rejected as malformed input.
func decodeCreateRequest(w http.ResponseWriter, r *http.Request) (CreateTodoRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	var req CreateTodoRequest
	if err := decoder.Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			return CreateTodoRequest{}, nil
		}
		return CreateTodoRequest{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return CreateTodoRequest{}, errors.New("unexpected trailing data in request body")
	}
	return req, nil
}

func writeEnvelope(w http.ResponseWriter, bizErr error, data any) string {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if bizErr != nil {
		todoErr, ok := AsTodoError(bizErr)
		if !ok {
			todoErr = NewTodoError(CodeCreateFailed, "创建失败，请稍后重试")
			slog.Error("unexpected todo error", "error", bizErr)
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(Envelope{Code: todoErr.Code, Msg: todoErr.Message})
		return todoErr.Code
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(Envelope{Code: CodeOK, Msg: CodeMsgOK, Data: data})
	return CodeOK
}

func resolveTraceID(r *http.Request) string {
	if traceID := strings.TrimSpace(r.Header.Get("X-Trace-Id")); traceID != "" {
		if len(traceID) > 64 {
			return traceID[:64]
		}
		return traceID
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(buf[:])
}
