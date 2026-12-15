package todo

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

const timeLayout = "2006-01-02 15:04:05"

// TodoService 待办事项服务接口。
type TodoService interface {
	CreateTodo(ctx context.Context, identity Identity, req CreateTodoRequest) (CreateTodoResponse, error)
	GetTodo(ctx context.Context, identity Identity, req GetTodoRequest) (GetTodoResponse, error)
}

// TodoServiceImpl 待办事项服务实现。
type TodoServiceImpl struct {
	repo TodoRepository
	now  func() time.Time
}

// NewTodoServiceImpl 构造待办服务。
func NewTodoServiceImpl(repo TodoRepository) *TodoServiceImpl {
	return &TodoServiceImpl{repo: repo, now: time.Now}
}

// CreateTodo 创建待办事项，执行 R01~R06 校验。
func (s *TodoServiceImpl) CreateTodo(ctx context.Context, identity Identity, req CreateTodoRequest) (CreateTodoResponse, error) {
	name := strings.TrimSpace(req.ItemName)
	if name == "" {
		return CreateTodoResponse{}, NewBizError(CodeTodo001, "事项名称不能为空")
	}
	if utf8.RuneCountInString(name) > MaxItemNameLen {
		return CreateTodoResponse{}, NewBizError(CodeTodo001, "事项名称长度需在1~100字符")
	}
	var desc *string
	if req.ItemDesc != nil {
		trimmed := strings.TrimSpace(*req.ItemDesc)
		if utf8.RuneCountInString(trimmed) > MaxItemDescLen {
			return CreateTodoResponse{}, NewBizError(CodeTodo002, "事项描述长度不能超过1000字符")
		}
		if trimmed != "" {
			desc = &trimmed
		}
	}
	nowText := s.now().Format(timeLayout)
	record := TodoItem{
		TenantID:    identity.TenantID,
		UserID:      identity.UserID,
		ItemName:    name,
		ItemDesc:    desc,
		Status:      StatusTodo,
		IsDeleted:   DeleteFlagNo,
		GmtCreate:   nowText,
		GmtModified: nowText,
	}
	id, err := s.repo.Insert(ctx, record)
	if err != nil {
		return CreateTodoResponse{}, NewBizError(CodeTodo004, "创建失败，请重试")
	}
	return CreateTodoResponse{
		ID:        id,
		ItemName:  name,
		ItemDesc:  desc,
		Status:    StatusTodo,
		GmtCreate: nowText,
	}, nil
}

// GetTodo 按 ID 查询待办事项，执行 R07~R09 校验。
func (s *TodoServiceImpl) GetTodo(ctx context.Context, identity Identity, req GetTodoRequest) (GetTodoResponse, error) {
	if req.ID <= 0 {
		return GetTodoResponse{}, NewBizError(CodeTodo003, "待办事项不存在或无权访问")
	}
	item, ok, err := s.repo.SelectByID(ctx, identity.TenantID, req.ID)
	if err != nil {
		return GetTodoResponse{}, NewBizError(CodeTodo004, "查询失败，请重试")
	}
	if !ok {
		return GetTodoResponse{}, NewBizError(CodeTodo003, "待办事项不存在或无权访问")
	}
	return GetTodoResponse{
		ID:        item.ID,
		ItemName:  item.ItemName,
		ItemDesc:  item.ItemDesc,
		Status:    item.Status,
		GmtCreate: item.GmtCreate,
	}, nil
}
