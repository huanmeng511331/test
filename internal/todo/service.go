package todo

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
)

// TodoService 待办事项业务服务。
type TodoService interface {
	// CreateTodo 校验请求并写入待办记录，成功后返回创建结果。
	CreateTodo(ctx context.Context, tenant TenantContext, req CreateTodoRequest) (CreateTodoResponse, error)
}

// ServiceOptions 服务可选依赖，未指定时使用默认实现。
type ServiceOptions struct {
	// Logger 日志组件，默认 slog.Default()。
	Logger *slog.Logger
	// Switch 应急开关，默认基于环境变量 TODO_CREATE_ENABLED。
	Switch FeatureSwitch
	// Metrics 监控埋点，默认不记录。
	Metrics MetricsRecorder
}

// todoServiceImpl TodoService 默认实现。
type todoServiceImpl struct {
	repo    Repository
	now     func() time.Time
	logger  *slog.Logger
	sw      FeatureSwitch
	metrics MetricsRecorder
}

// NewTodoService 创建 TodoService，now 用于注入时钟便于测试。
func NewTodoService(repo Repository, now func() time.Time) TodoService {
	return NewTodoServiceWithOptions(repo, now, ServiceOptions{})
}

// NewTodoServiceWithOptions 创建 TodoService 并注入日志、开关、埋点组件。
func NewTodoServiceWithOptions(repo Repository, now func() time.Time, opts ServiceOptions) TodoService {
	if now == nil {
		now = time.Now
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	sw := opts.Switch
	if sw == nil {
		sw = EnvFeatureSwitch{}
	}
	metrics := opts.Metrics
	if metrics == nil {
		metrics = noopMetrics{}
	}
	return &todoServiceImpl{repo: repo, now: now, logger: logger, sw: sw, metrics: metrics}
}

// CreateTodo 实现 S01 创建待办：R01~R04 校验，R05 不校验唯一性，R06 返回主键与时间。
func (s *todoServiceImpl) CreateTodo(ctx context.Context, tenant TenantContext, req CreateTodoRequest) (CreateTodoResponse, error) {
	start := time.Now()
	result := CodeSuccess
	defer func() {
		s.metrics.RecordCreateTodo(result, time.Since(start))
	}()

	if ctx == nil {
		ctx = context.Background()
	}
	traceID := TraceIDFromContext(ctx)
	tenantID := tenant.TenantID

	fail := func(code string, msg string, logLevel slog.Level, attrs ...any) (CreateTodoResponse, error) {
		result = code
		s.logger.Log(ctx, logLevel, "create todo failed",
			append([]any{
				"trace_id", traceID,
				"tenant_id", tenantID,
				"code", code,
				"elapsed_ms", time.Since(start).Milliseconds(),
			}, attrs...)...)
		return CreateTodoResponse{}, newBizError(code, msg)
	}

	if !s.sw.Enabled(SwitchTodoCreateEnabled) {
		return fail(CodeSystemError, "系统异常，请稍后重试", slog.LevelWarn, "reason", "switch_disabled")
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return fail(CodeEmptyTitle, "事项名称不能为空", slog.LevelWarn)
	}
	if utf8.RuneCountInString(title) > MaxTitleLength {
		return fail(CodeTitleTooLong, "事项名称不能超过128字符", slog.LevelWarn)
	}
	description := req.Description
	if utf8.RuneCountInString(description) > MaxDescriptionLength {
		return fail(CodeDescriptionTooLong, "事项描述不能超过1024字符", slog.LevelWarn)
	}
	if tenantID <= 0 {
		return fail(CodeInvalidTenant, "租户信息无效", slog.LevelWarn)
	}
	if s.repo == nil {
		return fail(CodeSystemError, "系统异常，请稍后重试", slog.LevelError, "error", "repository is nil")
	}

	now := s.now()
	item := &Todo{
		TenantID:    tenantID,
		Title:       title,
		Description: description,
		GmtCreate:   now,
		GmtModified: now,
	}
	dbCtx, cancel := context.WithTimeout(ctx, DBTimeout)
	defer cancel()
	id, err := s.repo.Insert(dbCtx, item)
	if err != nil {
		return fail(CodeSystemError, "系统异常，请稍后重试", slog.LevelError, "error", err.Error())
	}
	return CreateTodoResponse{
		ID:          id,
		Title:       item.Title,
		Description: item.Description,
		GmtCreate:   now.Format(GmtTimeLayout),
	}, nil
}
