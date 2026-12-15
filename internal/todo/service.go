package todo

import (
	"context"
	"log"
	"strings"
	"time"
	"unicode/utf8"
)

// 业务规则常量。
const (
	timeLayout       = "2006-01-02 15:04:05"
	MaxItemNameLen   = 64
	MaxItemDescLen   = 512
	DefaultTenantID  = int64(0)
	DefaultIsDeleted = 0
)

// zoneCST 固定使用 UTC+8 时区。
var zoneCST = time.FixedZone("CST", 8*3600)

// TodoItemService 待办事项服务接口。
type TodoItemService interface {
	CreateTodoItem(ctx context.Context, req CreateTodoItemRequest) (CreateTodoItemResult, error)
}

// TodoItemServiceImpl 待办事项服务实现。
type TodoItemServiceImpl struct {
	repo          TodoItemRepository
	now           func() time.Time
	createEnabled bool
}

// NewTodoItemServiceImpl 构造待办服务，默认开启创建功能开关。
func NewTodoItemServiceImpl(repo TodoItemRepository) *TodoItemServiceImpl {
	return &TodoItemServiceImpl{
		repo:          repo,
		now:           func() time.Time { return time.Now().In(zoneCST) },
		createEnabled: true,
	}
}

// SetCreateEnabled 设置创建功能开关 todo.create.enabled。
func (s *TodoItemServiceImpl) SetCreateEnabled(enabled bool) {
	s.createEnabled = enabled
}

// CreateTodoItem 创建待办事项，执行 R01~R08 业务规则。
func (s *TodoItemServiceImpl) CreateTodoItem(ctx context.Context, req CreateTodoItemRequest) (CreateTodoItemResult, error) {
	identity, ok := IdentityFromContext(ctx)
	if !ok {
		return CreateTodoItemResult{}, NewBizError(CodeTodo004, MsgTodo004)
	}
	if !s.createEnabled {
		return CreateTodoItemResult{}, NewBizError(CodeTodo006, MsgTodo006)
	}

	itemName := strings.TrimSpace(req.ItemName)
	if itemName == "" {
		return CreateTodoItemResult{}, NewBizError(CodeTodo001, MsgTodo001)
	}
	if utf8.RuneCountInString(itemName) > MaxItemNameLen {
		return CreateTodoItemResult{}, NewBizError(CodeTodo002, MsgTodo002)
	}
	if utf8.RuneCountInString(req.ItemDesc) > MaxItemDescLen {
		return CreateTodoItemResult{}, NewBizError(CodeTodo003, MsgTodo003)
	}

	now := s.now()
	entity := TodoItem{
		TenantID:    identity.TenantID,
		ItemName:    itemName,
		ItemDesc:    req.ItemDesc,
		CreatorID:   identity.CreatorID,
		IsDeleted:   DefaultIsDeleted,
		GmtCreate:   now,
		GmtModified: now,
	}
	id, err := s.repo.InsertWithTransaction(ctx, entity)
	if err != nil {
		log.Printf("create todo_item failed traceId=%s tenant=%d creator=%s err=%+v",
			TraceIDFromContext(ctx), identity.TenantID, identity.CreatorID, err)
		return CreateTodoItemResult{}, NewBizError(CodeTodo006, MsgTodo006)
	}
	return CreateTodoItemResult{
		ID:        id,
		ItemName:  itemName,
		GmtCreate: now.Format(timeLayout),
	}, nil
}
