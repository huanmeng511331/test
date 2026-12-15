package todo

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
)

// Service 待办事项业务接口（S01）。
type Service interface {
	// CreateTodo 校验并入参并创建待办事项，返回新建主键。
	CreateTodo(ctx context.Context, request CreateTodoRequest) (CreateTodoResponse, error)
}

// TodoServiceImpl 待办事项业务实现。
type TodoServiceImpl struct {
	repo   Repository
	logger *slog.Logger
	now    func() time.Time
}

// NewTodoServiceImpl 创建待办事项业务服务。
func NewTodoServiceImpl(repo Repository) *TodoServiceImpl {
	return &TodoServiceImpl{
		repo:   repo,
		logger: slog.Default(),
		now:    time.Now,
	}
}

// CreateTodo 按业务规则 R03–R06 校验并持久化待办事项。
func (s *TodoServiceImpl) CreateTodo(ctx context.Context, request CreateTodoRequest) (CreateTodoResponse, error) {
	start := s.now()
	title := strings.TrimSpace(request.Title)
	if title == "" {
		s.logger.Warn("create todo rejected: empty title", "code", CodeTitleEmpty)
		return CreateTodoResponse{}, newBizError(CodeTitleEmpty, nil)
	}
	if utf8.RuneCountInString(title) > MaxTitleLength {
		s.logger.Warn("create todo rejected: title too long", "code", CodeTitleTooLong)
		return CreateTodoResponse{}, newBizError(CodeTitleTooLong, nil)
	}
	if utf8.RuneCountInString(request.Description) > MaxDescriptionLength {
		s.logger.Warn("create todo rejected: description too long", "code", CodeDescriptionTooLong)
		return CreateTodoResponse{}, newBizError(CodeDescriptionTooLong, nil)
	}

	now := s.now()
	item := &TodoItemDO{
		TenantID:    request.Operator.TenantID,
		UserID:      request.Operator.UserID,
		Title:       title,
		Description: request.Description,
		IsDeleted:   IsDeletedNo,
		GmtCreate:   now,
		GmtModified: now,
	}

	id, err := s.repo.Insert(ctx, item)
	if err != nil {
		s.logger.Error("create todo failed: repository insert error",
			"code", CodeInternalError,
			"tenantId", item.TenantID,
			"userId", item.UserID,
			"error", err)
		return CreateTodoResponse{}, newBizError(CodeInternalError, err)
	}

	s.logger.Info("create todo succeeded",
		"id", id,
		"tenantId", item.TenantID,
		"userId", item.UserID,
		"costMs", time.Since(start).Milliseconds())
	return CreateTodoResponse{ID: id}, nil
}
