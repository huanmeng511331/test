package todo

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"todo-service/internal/common"
)

// dbTimeout bounds a single persistence call so a stalled database cannot
// block request handling indefinitely (reliability G9.2).
const dbTimeout = 3 * time.Second

// Switcher exposes the emergency/gray switch for the create feature.
// A read failure must fall back to enabled so the main flow is not broken (R01).
type Switcher interface {
	CreateEnabled(tenantID int64) bool
}

// AlwaysEnabledSwitcher is the default switch implementation.
type AlwaysEnabledSwitcher struct{}

// CreateEnabled always returns true.
func (AlwaysEnabledSwitcher) CreateEnabled(_ int64) bool { return true }

// TodoService implements the create-todo business rules.
type TodoService struct {
	repo     TodoRepository
	switcher Switcher
	now      func() time.Time
	logger   *slog.Logger
}

// NewTodoService builds a TodoService with production defaults.
func NewTodoService(repo TodoRepository, switcher Switcher) *TodoService {
	if switcher == nil {
		switcher = AlwaysEnabledSwitcher{}
	}
	return &TodoService{
		repo:     repo,
		switcher: switcher,
		now:      time.Now,
		logger:   slog.Default(),
	}
}

// CreateTodo validates the request, assembles the entity and persists it.
func (s *TodoService) CreateTodo(ctx context.Context, req CreateTodoRequest) (CreateTodoResponse, error) {
	user, ok := common.UserFromContext(ctx)
	if !ok {
		return CreateTodoResponse{}, NewTodoError(CodeUnauthorized, "未登录或登录态失效")
	}

	// R01: emergency switch checked first after request parsing.
	if !s.isCreateEnabled(user.TenantID) {
		return CreateTodoResponse{}, NewTodoError(CodeFeatureClosed, "功能暂未开放")
	}

	// R02 / R03: title required, trimmed, 1~100 runes.
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return CreateTodoResponse{}, NewTodoError(CodeParamInvalid, "事项名称不能为空")
	}
	if utf8.RuneCountInString(title) > TitleMaxLen {
		return CreateTodoResponse{}, NewTodoError(CodeParamInvalid, "事项名称长度不能超过100")
	}

	// R04: description optional, at most 500 runes.
	if utf8.RuneCountInString(req.Description) > DescMaxLen {
		return CreateTodoResponse{}, NewTodoError(CodeDescTooLong, "事项描述长度不能超过500")
	}

	// R05: server-side ownership, flags and timestamps (explicit UTC).
	now := s.now().UTC()
	entity := TodoItemEntity{
		TenantID:    user.TenantID,
		Title:       title,
		Description: req.Description,
		CreatorID:   user.UserID,
		IsDeleted:   IsDeletedNo,
		GmtCreate:   now,
		GmtModified: now,
	}

	insertCtx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	id, err := s.repo.Insert(insertCtx, entity)
	if err != nil {
		s.logger.Error("create todo failed",
			"code", CodeCreateFailed,
			"creatorId", maskUserID(user.UserID),
			"titleLength", utf8.RuneCountInString(title),
			"error", err)
		return CreateTodoResponse{}, WrapTodoError(CodeCreateFailed, "创建失败，请稍后重试", err)
	}

	// R06: return only the new primary key.
	return CreateTodoResponse{ID: id}, nil
}

// isCreateEnabled reads the switch defensively; any failure falls back to enabled.
func (s *TodoService) isCreateEnabled(tenantID int64) (enabled bool) {
	enabled = true
	defer func() {
		if recovered := recover(); recovered != nil {
			s.logger.Warn("switch check panicked, fallback to enabled", "reason", recovered)
			enabled = true
		}
	}()
	return s.switcher.CreateEnabled(tenantID)
}

// maskUserID masks the middle of the user identifier for logging.
func maskUserID(userID string) string {
	runes := []rune(userID)
	if len(runes) <= 2 {
		return "**"
	}
	return string(runes[:1]) + "***" + string(runes[len(runes)-1:])
}
