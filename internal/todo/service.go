package todo

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// dbWriteTimeout DB 写入超时阈值（系分 6.3：写超时 2s，超时快速失败，不做服务端自动重试以避免重复写入，A07）。
const dbWriteTimeout = 2 * time.Second

// AddItemRequest 新增待办事项入参（系分 S01）：
// title/description 已由 Handler 完成 R01/R02 校验，creatorId 由登录态注入（R03）。
type AddItemRequest struct {
	Title       string
	Description string
	CreatorID   string
}

// AddItemResult 新增待办事项出参（系分 S01）。
type AddItemResult struct {
	ID        int64     // 创建的待办记录标识（自增主键）
	GmtCreate time.Time // 创建时间（出参格式化为 yyyy-MM-dd HH:mm:ss）
}

// TodoItemService 待办事项业务服务（系分 S01）。
type TodoItemService interface {
	// AddItem 新增待办事项：组装记录（creator_id 注入）并持久化，返回记录标识与创建时间。
	AddItem(ctx context.Context, req AddItemRequest) (AddItemResult, error)
}

// todoItemServiceImpl TodoItemService 实现（规约：接口与实现分离，实现类以 Impl 后缀区分）。
type todoItemServiceImpl struct {
	repository TodoItemRepository
	now        func() time.Time // 时间注入点，便于测试可重复（unit-testing：不依赖系统时间）
}

// NewTodoItemService 构造待办事项业务服务。
func NewTodoItemService(repository TodoItemRepository) TodoItemService {
	return &todoItemServiceImpl{repository: repository, now: time.Now}
}

// AddItem 实现 S01 新增待办事项。
func (s *todoItemServiceImpl) AddItem(ctx context.Context, req AddItemRequest) (AddItemResult, error) {
	// 防御：creator_id 必须来自登录态（R03）；正常链路由登录中间件注入，为空视为登录态缺失，拒绝落库。
	if strings.TrimSpace(req.CreatorID) == "" {
		return AddItemResult{}, errUnauthorized()
	}
	// 组装记录：gmt_create/gmt_modified 由服务端逻辑维护（系分 5.1.1.1），
	// 截断到秒与 MySQL DATETIME 默认精度一致，保证出参时间与落库时间一致。
	now := s.now().Truncate(time.Second)
	item := TodoItem{
		Title:       req.Title,
		Description: req.Description,
		CreatorID:   req.CreatorID,
		GmtCreate:   now,
		GmtModified: now,
	}
	// DB 写超时控制（系分 6.3），超时快速失败返回 500/TODO_999（异常场景表）。
	ctx, cancel := context.WithTimeout(ctx, dbWriteTimeout)
	defer cancel()
	id, err := s.repository.Insert(ctx, item)
	if err != nil {
		return AddItemResult{}, fmt.Errorf("todo item service add: %w", err)
	}
	return AddItemResult{ID: id, GmtCreate: now}, nil
}
