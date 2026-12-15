package todo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
)

// TodoService 新增待办业务编排。
type TodoService struct {
	repo TodoRepository
	log  *slog.Logger
	now  func() time.Time
}

// NewTodoService 创建业务服务，now 为空时使用系统当前时间。
func NewTodoService(repo TodoRepository, logger *slog.Logger, now func() time.Time) *TodoService {
	if logger == nil {
		logger = slog.Default()
	}
	if now == nil {
		now = time.Now
	}
	return &TodoService{repo: repo, log: logger, now: now}
}

// CreateTodo 创建待办事项，对应系分 S01、规则 R01~R09。
func (s *TodoService) CreateTodo(ctx context.Context, req CreateTodoRequest, userCtx UserContext) (TodoItemDTO, error) {
	if strings.TrimSpace(userCtx.UserID) == "" {
		return TodoItemDTO{}, NewBizError(CodeNoLoginUser, "未获取到登录用户信息", nil)
	}
	tenantID := userCtx.TenantID
	if tenantID == "" {
		tenantID = DefaultTenantID
	}
	name := strings.TrimSpace(req.ItemName)
	if name == "" {
		return TodoItemDTO{}, NewBizError(CodeNameEmpty, "事项名称不能为空", nil)
	}
	if utf8.RuneCountInString(name) > MaxItemNameLen {
		return TodoItemDTO{}, NewBizError(CodeNameTooLong, "事项名称长度超过 100 字符", nil)
	}
	if utf8.RuneCountInString(req.Description) > MaxDescriptionLen {
		return TodoItemDTO{}, NewBizError(CodeDescTooLong, "事项描述长度超过 1000 字符", nil)
	}
	reqID := strings.TrimSpace(req.ClientRequestID)
	if !isValidClientRequestID(reqID) {
		return TodoItemDTO{}, NewBizError(CodeInvalidReqID, "幂等键不能为空或格式非法", nil)
	}

	existing, err := s.repo.SelectByUserAndRequestId(ctx, tenantID, userCtx.UserID, reqID)
	if err != nil {
		s.log.Error("todo.idempotent_query_failed", "userId", userCtx.UserID, "tenantId", tenantID,
			"clientRequestId", reqID, "err", err)
		return TodoItemDTO{}, NewBizError(CodeWriteFailed, "待办写入失败，请稍后重试", err)
	}
	if existing != nil {
		s.log.Info("todo.create_idempotent_hit", "userId", userCtx.UserID, "tenantId", tenantID,
			"clientRequestId", reqID, "todoId", existing.ID)
		return toDTO(existing), nil
	}

	now := s.now()
	entity := &TodoItem{
		TenantID:        tenantID,
		UserID:          userCtx.UserID,
		ItemName:        name,
		Description:     req.Description,
		Status:          TodoStatusPending,
		ClientRequestID: reqID,
		IsDeleted:       DeleteFlagNormal,
		GmtCreate:       now,
		GmtModified:     now,
	}
	id, err := s.repo.Insert(ctx, entity)
	if err != nil {
		if errors.Is(err, ErrDuplicateKey) {
			return s.resolveDuplicate(ctx, tenantID, userCtx.UserID, reqID)
		}
		s.log.Error("todo.insert_failed", "userId", userCtx.UserID, "tenantId", tenantID,
			"clientRequestId", reqID, "err", err)
		return TodoItemDTO{}, NewBizError(CodeWriteFailed, "待办写入失败，请稍后重试", err)
	}
	entity.ID = id
	s.log.Info("todo.create_success", "userId", userCtx.UserID, "tenantId", tenantID,
		"clientRequestId", reqID, "todoId", id, "description", truncateForLog(entity.Description))
	return toDTO(entity), nil
}

// FindByIdempotentKey 按幂等键查询已有待办，对应系分 S02。
func (s *TodoService) FindByIdempotentKey(ctx context.Context, tenantID, userID, clientRequestID string) (*TodoItemDTO, error) {
	if tenantID == "" {
		tenantID = DefaultTenantID
	}
	entity, err := s.repo.SelectByUserAndRequestId(ctx, tenantID, userID, clientRequestID)
	if err != nil {
		return nil, NewBizError(CodeWriteFailed, "待办写入失败，请稍后重试", err)
	}
	if entity == nil {
		return nil, nil
	}
	dto := toDTO(entity)
	return &dto, nil
}

// resolveDuplicate 唯一索引冲突后回查已有记录并返回，保证幂等。
func (s *TodoService) resolveDuplicate(ctx context.Context, tenantID, userID, reqID string) (TodoItemDTO, error) {
	s.log.Warn("todo.unique_conflict", "userId", userID, "tenantId", tenantID, "clientRequestId", reqID)
	existing, err := s.repo.SelectByUserAndRequestId(ctx, tenantID, userID, reqID)
	if err != nil {
		s.log.Error("todo.conflict_query_failed", "userId", userID, "err", err)
		return TodoItemDTO{}, NewBizError(CodeWriteFailed, "待办写入失败，请稍后重试", err)
	}
	if existing == nil {
		return TodoItemDTO{}, NewBizError(CodeWriteFailed, "待办写入失败，请稍后重试", nil)
	}
	return toDTO(existing), nil
}

func toDTO(entity *TodoItem) TodoItemDTO {
	return TodoItemDTO{
		ID:          entity.ID,
		ItemName:    entity.ItemName,
		Description: entity.Description,
		Status:      int(entity.Status),
		GmtCreate:   entity.GmtCreate.Format(TimeLayout),
	}
}

// isValidClientRequestID 校验幂等键：1~64 字符，仅允许字母、数字、短横线、下划线（UUID 兼容）。
func isValidClientRequestID(id string) bool {
	if id == "" || utf8.RuneCountInString(id) > MaxClientRequestLen {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return false
		}
	}
	return true
}

// truncateForLog 日志中描述截断至 64 字符（按字符边界），防止日志过长与泄漏全文。
func truncateForLog(s string) string {
	if utf8.RuneCountInString(s) <= LogDescriptionMaxLen {
		return s
	}
	runes := []rune(s)
	return fmt.Sprintf("%s...(truncated,total=%d)", string(runes[:LogDescriptionMaxLen]), len(runes))
}
