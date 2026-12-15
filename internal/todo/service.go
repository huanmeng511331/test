package todo

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

// TodoService 待办事项业务服务。
type TodoService interface {
	// CreateTodo 校验请求并写入待办记录，成功后返回创建结果。
	CreateTodo(ctx context.Context, tenant TenantContext, req CreateTodoRequest) (CreateTodoResponse, error)
}

// todoServiceImpl TodoService 默认实现。
type todoServiceImpl struct {
	repo Repository
	now  func() time.Time
}

// NewTodoService 创建 TodoService，now 用于注入时钟便于测试。
func NewTodoService(repo Repository, now func() time.Time) TodoService {
	if now == nil {
		now = time.Now
	}
	return &todoServiceImpl{repo: repo, now: now}
}

// CreateTodo 实现 S01 创建待办：R01~R04 校验，R05 不校验唯一性，R06 返回主键与时间。
func (s *todoServiceImpl) CreateTodo(ctx context.Context, tenant TenantContext, req CreateTodoRequest) (CreateTodoResponse, error) {
	if tenant.TenantID <= 0 {
		return CreateTodoResponse{}, newBizError(CodeInvalidTenant, "租户信息无效")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return CreateTodoResponse{}, newBizError(CodeEmptyTitle, "事项名称不能为空")
	}
	if utf8.RuneCountInString(title) > MaxTitleLength {
		return CreateTodoResponse{}, newBizError(CodeTitleTooLong, "事项名称不能超过128字符")
	}
	description := req.Description
	if utf8.RuneCountInString(description) > MaxDescriptionLength {
		return CreateTodoResponse{}, newBizError(CodeDescriptionTooLong, "事项描述不能超过1024字符")
	}

	now := s.now()
	item := &Todo{
		TenantID:    tenant.TenantID,
		Title:       title,
		Description: description,
		GmtCreate:   now,
		GmtModified: now,
	}
	id, err := s.repo.Insert(ctx, item)
	if err != nil {
		return CreateTodoResponse{}, newBizError(CodeSystemError, "系统异常，请稍后重试")
	}
	return CreateTodoResponse{
		ID:          id,
		Title:       item.Title,
		Description: item.Description,
		GmtCreate:   now.Format("2006-01-02 15:04:05"),
	}, nil
}
