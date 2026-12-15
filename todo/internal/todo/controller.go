package todo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"time"
)

// CreateSwitch 功能级写入开关，用于应急快速失败。
type CreateSwitch interface {
	Enabled(ctx context.Context) bool
}

// StaticSwitch 固定取值的开关实现。
type StaticSwitch bool

// Enabled 返回开关状态。
func (s StaticSwitch) Enabled(_ context.Context) bool {
	return bool(s)
}

// DBPinger 数据库连通性探测接口，用于就绪探针。
type DBPinger interface {
	PingContext(ctx context.Context) error
}

// TodoController 待办事项 HTTP 控制器。
type TodoController struct {
	service  TodoService
	logger   *slog.Logger
	sw       CreateSwitch
	metrics  Metrics
	pinger   DBPinger
	verifier GatewayVerifier
}

// ControllerOption 控制器可选配置。
type ControllerOption func(*TodoController)

// WithMetrics 注入控制器指标埋点。
func WithMetrics(metrics Metrics) ControllerOption {
	return func(c *TodoController) {
		if metrics != nil {
			c.metrics = metrics
		}
	}
}

// WithPinger 注入数据库探针。
func WithPinger(pinger DBPinger) ControllerOption {
	return func(c *TodoController) {
		if pinger != nil {
			c.pinger = pinger
		}
	}
}

// WithGatewayVerifier 注入网关身份签名校验器。
func WithGatewayVerifier(verifier GatewayVerifier) ControllerOption {
	return func(c *TodoController) {
		if verifier != nil {
			c.verifier = verifier
		}
	}
}

// NewTodoController 创建待办事项 HTTP 控制器。
func NewTodoController(service TodoService, logger *slog.Logger, sw CreateSwitch, opts ...ControllerOption) *TodoController {
	if logger == nil {
		logger = slog.Default()
	}
	if sw == nil {
		sw = StaticSwitch(true)
	}
	c := &TodoController{
		service:  service,
		logger:   logger,
		sw:       sw,
		metrics:  NoopMetrics{},
		verifier: NoopGatewayVerifier{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Register 注册待办相关路由。
func (c *TodoController) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/todo/create", c.handleCreate)
	mux.HandleFunc("/healthz", c.handleHealthz)
	mux.HandleFunc("/readyz", c.handleHealthz)
	mux.HandleFunc("/metrics", c.handleMetrics)
}

// handleHealthz 就绪探针，校验数据库可连，失败时返回 503 以让实例下线。
func (c *TodoController) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if c.pinger != nil {
		ctx, cancel := context.WithTimeout(r.Context(), HealthCheckTimeout)
		defer cancel()
		if err := c.pinger.PingContext(ctx); err != nil {
			c.logger.Warn("readiness check failed", "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}

// handleMetrics 输出核心链路指标，供监控系统抓取。
func (c *TodoController) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	if renderer, ok := c.metrics.(interface{ Render() string }); ok {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if _, err := io.WriteString(w, renderer.Render()); err != nil {
			c.logger.Warn("write metrics failed", "error", err)
		}
		return
	}
	writeResponse(w, c.logger, http.StatusOK, Response{Code: CodeOK, Msg: MsgSuccess})
}

type requestOutcome struct {
	status int
	code   string
}

func (c *TodoController) handleCreate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	c.metrics.IncRequest()
	requestID := r.Header.Get("X-Request-Id")
	var outcome requestOutcome
	defer func() {
		c.metrics.ObserveLatency(time.Since(start))
		c.metrics.IncResultCode(outcome.code)
		creatorID := r.Header.Get(HeaderCreatorID)
		c.logger.Info("create todo request",
			"requestId", requestID,
			"creatorId", creatorID,
			"path", r.URL.Path,
			"method", r.Method,
			"durationMs", time.Since(start).Milliseconds(),
			"code", outcome.code,
		)
	}()
	respond := func(status int, code, msg string, data any) {
		outcome = requestOutcome{status: status, code: code}
		writeResponse(w, c.logger, status, Response{Code: code, Msg: msg, Data: data})
	}

	if r.Method != http.MethodPost {
		appErr := ErrMethodNotAllowed()
		respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
		return
	}
	if c.sw != nil && !c.sw.Enabled(r.Context()) {
		appErr := ErrServiceUnavailable()
		respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		c.logger.Warn("unsupported content type", "requestId", requestID, "error", err)
		appErr := ErrInvalidRequest()
		respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		c.logger.Warn("read request body failed", "requestId", requestID, "error", err)
		appErr := ErrInvalidRequest()
		respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
		return
	}
	var req CreateTodoRequest
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&req); err != nil {
		c.logger.Warn("decode request body failed", "requestId", requestID, "error", err)
		appErr := ErrInvalidRequest()
		respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
		return
	}
	if decoder.More() {
		c.logger.Warn("request body contains trailing data", "requestId", requestID)
		appErr := ErrInvalidRequest()
		respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
		return
	}
	if req.RequestID != "" {
		requestID = req.RequestID
	}
	ctx := r.Context()
	identity, err := IdentityFromHeaders(r.Header)
	if err != nil {
		appErr := ErrIdentityMissing()
		respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
		return
	}
	if c.verifier != nil {
		if err := c.verifier.Verify(r.Header, identity); err != nil {
			c.logger.Warn("gateway identity verification failed", "requestId", requestID, "error", err)
			appErr := ErrIdentityMissing()
			respond(appErr.HTTPStatus, appErr.Code, appErr.Msg, nil)
			return
		}
	}
	ctx = WithIdentity(ctx, identity)

	result, err := c.service.CreateTodo(ctx, req)
	if err != nil {
		c.writeError(w, r, requestID, err, &outcome)
		return
	}
	data := CreateTodoData{
		ID:          result.ID,
		Title:       html.EscapeString(result.Title),
		Description: html.EscapeString(result.Description),
		Status:      result.Status,
		GmtCreate:   result.GmtCreate.Format(TimeLayout),
	}
	respond(http.StatusOK, CodeOK, MsgSuccess, data)
}

func (c *TodoController) writeError(w http.ResponseWriter, r *http.Request, requestID string, err error, outcome *requestOutcome) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		c.logger.Warn("create todo rejected", "requestId", requestID, "code", appErr.Code)
		if outcome != nil {
			*outcome = requestOutcome{status: appErr.HTTPStatus, code: appErr.Code}
		}
		writeResponse(w, c.logger, appErr.HTTPStatus, Response{Code: appErr.Code, Msg: appErr.Msg})
		return
	}
	c.logger.Error("create todo failed", "requestId", requestID, "path", r.URL.Path, "error", err)
	if outcome != nil {
		*outcome = requestOutcome{status: http.StatusInternalServerError, code: CodeInternalError}
	}
	writeResponse(w, c.logger, http.StatusInternalServerError, Response{Code: CodeInternalError, Msg: msgInternalError})
}

func writeResponse(w http.ResponseWriter, logger *slog.Logger, status int, response Response) {
	if logger == nil {
		logger = slog.Default()
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Warn("write response failed", "error", err)
	}
}
