package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"todo-service/internal/todo/errcode"
	"todo-service/internal/todo/model"
	"todo-service/internal/todo/repository"
)

const (
	maxTitleLength       = 100
	maxDescriptionLength = 500
	maxRequestIDLength   = 64
	timeLayout           = "2006-01-02 15:04:05"
	dbTimeout            = 3 * time.Second
)

var (
	requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	nowFunc          = time.Now
	generateIDFunc   = generateRequestID
)

// todoServiceImpl 待办业务实现。
type todoServiceImpl struct {
	repo   repository.TodoRepository
	logger *slog.Logger
}

// NewTodoServiceImpl 创建待办业务实现。
func NewTodoServiceImpl(repo repository.TodoRepository, logger *slog.Logger) TodoService {
	if logger == nil {
		logger = slog.Default()
	}
	return &todoServiceImpl{repo: repo, logger: logger}
}

// CreateTodo 创建待办事项，执行参数校验与幂等控制。
func (s *todoServiceImpl) CreateTodo(ctx context.Context, req model.CreateTodoRequest) (*model.CreateTodoResponse, error) {
	if req.TenantID <= 0 || strings.TrimSpace(req.UserID) == "" {
		return nil, errcode.ErrUnauthorized()
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errcode.ErrInvalidParam("事项名称不能为空")
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return nil, errcode.ErrTitleTooLong()
	}
	if utf8.RuneCountInString(req.Description) > maxDescriptionLength {
		return nil, errcode.ErrDescriptionTooLong()
	}

	requestID := req.RequestID
	if requestID == "" {
		generated, err := generateIDFunc()
		if err != nil {
			s.logger.Error("generate requestId failed", "err", err)
			return nil, errcode.ErrSystemBusy()
		}
		requestID = generated
	} else if !isValidRequestID(requestID) {
		return nil, errcode.ErrInvalidRequestID()
	}

	existing, err := s.findWithTimeout(ctx, req.TenantID, requestID)
	if err != nil {
		s.logger.Error("find todo by requestId failed", "tenantId", req.TenantID, "userId", req.UserID, "err", err)
		return nil, errcode.ErrSystemBusy()
	}
	if existing != nil {
		return toResponse(existing), nil
	}

	now := nowFunc()
	item := repository.NewTodoItem(req.TenantID, req.UserID, requestID, title, req.Description, now)
	id, err := s.insertWithTimeout(ctx, item)
	if errors.Is(err, repository.ErrDuplicateKey) {
		s.logger.Info("duplicate requestId hit, query existing todo", "tenantId", req.TenantID, "userId", req.UserID, "requestId", requestID)
		existing, findErr := s.findWithTimeout(ctx, req.TenantID, requestID)
		if findErr != nil {
			s.logger.Error("re-query todo by requestId failed", "tenantId", req.TenantID, "userId", req.UserID, "err", findErr)
			return nil, errcode.ErrSystemBusy()
		}
		if existing == nil {
			s.logger.Error("todo not found after duplicate key conflict", "tenantId", req.TenantID, "requestId", requestID)
			return nil, errcode.ErrSystemBusy()
		}
		return toResponse(existing), nil
	}
	if err != nil {
		s.logger.Error("insert todo failed", "tenantId", req.TenantID, "userId", req.UserID, "err", err)
		return nil, errcode.ErrSystemBusy()
	}
	item.ID = id

	return toResponse(item), nil
}

// findWithTimeout 为仓储查询增加超时兜底，避免下游抖动导致请求堆积。
func (s *todoServiceImpl) findWithTimeout(ctx context.Context, tenantID int64, requestID string) (*model.TodoItem, error) {
	queryCtx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	return s.repo.FindByTenantAndRequestID(queryCtx, tenantID, requestID)
}

// insertWithTimeout 为仓储写入增加超时兜底。
func (s *todoServiceImpl) insertWithTimeout(ctx context.Context, item *model.TodoItem) (int64, error) {
	insertCtx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	return s.repo.Insert(insertCtx, item)
}

// isValidRequestID 校验请求幂等标识：长度 1~64，仅字母/数字/连字符/下划线。
func isValidRequestID(requestID string) bool {
	if requestID == "" || len(requestID) > maxRequestIDLength {
		return false
	}
	return requestIDPattern.MatchString(requestID)
}

// toResponse 将数据对象转换为返回对象。
func toResponse(item *model.TodoItem) *model.CreateTodoResponse {
	return &model.CreateTodoResponse{
		ID:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		Status:      item.Status,
		RequestID:   item.RequestID,
		GmtCreate:   item.GmtCreate.Format(timeLayout),
	}
}

// generateRequestID 生成服务端幂等标识（UUID v4 格式）。
func generateRequestID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("read random bytes failed: %w", err)
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16]), nil
}
