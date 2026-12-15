package todo

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// TodoService 待办事项业务服务。
type TodoService interface {
	CreateTodo(ctx context.Context, req CreateTodoRequest) (CreateTodoResult, error)
}

type todoServiceImpl struct {
	repo     TodoRepository
	identity IdentityProvider
	metrics  Metrics
	now      func() time.Time
}

// ServiceOption 待办事项业务服务可选配置。
type ServiceOption func(*todoServiceImpl)

// WithServiceMetrics 注入服务层指标埋点。
func WithServiceMetrics(metrics Metrics) ServiceOption {
	return func(s *todoServiceImpl) {
		if metrics != nil {
			s.metrics = metrics
		}
	}
}

// NewTodoService 创建待办事项业务服务实现。
func NewTodoService(repo TodoRepository, identity IdentityProvider, opts ...ServiceOption) TodoService {
	s := &todoServiceImpl{repo: repo, identity: identity, metrics: NoopMetrics{}, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// CreateTodo 校验入参、填充归属与默认值后持久化待办事项。
func (s *todoServiceImpl) CreateTodo(ctx context.Context, req CreateTodoRequest) (CreateTodoResult, error) {
	identity, err := s.identity.GetIdentity(ctx)
	if err != nil {
		return CreateTodoResult{}, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return CreateTodoResult{}, ErrTitleEmpty()
	}
	if utf8.RuneCountInString(title) > TitleMaxLength {
		return CreateTodoResult{}, ErrTitleTooLong()
	}
	description := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(description) > DescriptionMaxLength {
		return CreateTodoResult{}, ErrDescriptionTooLong()
	}
	requestID := strings.TrimSpace(req.RequestID)
	if utf8.RuneCountInString(requestID) > RequestIDMaxLength {
		return CreateTodoResult{}, ErrRequestIDTooLong()
	}

	now := s.now()
	item := &TodoItem{
		TenantID:    identity.TenantID,
		Title:       title,
		Description: description,
		CreatorID:   identity.CreatorID,
		Status:      StatusPending,
		IsDeleted:   NotDeleted,
		RequestID:   requestID,
		GmtCreate:   now,
		GmtModified: now,
	}
	writeCtx, cancel := context.WithTimeout(ctx, DBWriteTimeout)
	defer cancel()
	writeStart := time.Now()
	id, err := s.repo.Insert(writeCtx, item)
	s.metrics.ObserveDBWrite(time.Since(writeStart))
	if err != nil {
		return CreateTodoResult{}, fmt.Errorf("insert todo item: %w", err)
	}
	if id <= 0 {
		return CreateTodoResult{}, fmt.Errorf("insert todo item: invalid generated id %d", id)
	}
	s.metrics.IncTenantCreate(identity.TenantID)
	return CreateTodoResult{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      int(item.Status),
		GmtCreate:   now,
	}, nil
}
