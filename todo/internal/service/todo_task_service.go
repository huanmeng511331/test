package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"aiwork/todo/internal/model"
	"aiwork/todo/internal/repo"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type todoTaskServiceImpl struct {
	taskRepo repo.TodoTaskRepository
	idemRepo repo.TodoIdempotentRepository
	tx       repo.Transactor
}

// NewTodoTaskService 构造待办事项业务服务实现。
func NewTodoTaskService(taskRepo repo.TodoTaskRepository, idemRepo repo.TodoIdempotentRepository, tx repo.Transactor) TodoTaskService {
	return &todoTaskServiceImpl{taskRepo: taskRepo, idemRepo: idemRepo, tx: tx}
}

// CreateTask 校验入参、处理幂等并落库待办事项（F01/F02/F03/F04）。
func (s *todoTaskServiceImpl) CreateTask(ctx context.Context, req CreateTaskRequest) (CreateTaskResponse, error) {
	identity, ok := UserIdentityFromContext(ctx)
	if !ok {
		return CreateTaskResponse{}, model.NewAppError(model.ResultTodo004, "未获取到登录用户身份", nil)
	}

	title := strings.TrimSpace(req.TaskTitle)
	if err := validateTitle(title); err != nil {
		return CreateTaskResponse{}, err
	}
	if err := validateDesc(req.TaskDesc); err != nil {
		return CreateTaskResponse{}, err
	}
	if err := validateRequestID(req.RequestID); err != nil {
		return CreateTaskResponse{}, err
	}

	existing, err := s.idemRepo.GetByIdempotentKey(ctx, identity.TenantID, identity.UserID, req.RequestID)
	if err == nil {
		return CreateTaskResponse{TaskID: existing.TaskID}, nil
	}
	if !errors.Is(err, repo.ErrNotFound) {
		return CreateTaskResponse{}, model.NewAppError(model.ResultTodo005, "系统内部错误", err)
	}

	task := &model.TodoTask{
		TenantID:  identity.TenantID,
		UserID:    identity.UserID,
		TaskTitle: title,
		TaskDesc:  req.TaskDesc,
		Status:    model.TodoStatusPending,
		RequestID: req.RequestID,
		IsDeleted: model.NotDeleted,
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if insertErr := s.taskRepo.Insert(txCtx, task); insertErr != nil {
			return insertErr
		}
		record := &model.TodoIdempotentRecord{
			TenantID:  identity.TenantID,
			UserID:    identity.UserID,
			RequestID: req.RequestID,
			TaskID:    task.ID,
		}
		return s.idemRepo.Insert(txCtx, record)
	})
	if err == nil {
		return CreateTaskResponse{TaskID: task.ID}, nil
	}
	if errors.Is(err, repo.ErrDuplicateKey) {
		return s.resolveDuplicate(ctx, identity, req.RequestID)
	}
	return CreateTaskResponse{}, model.NewAppError(model.ResultTodo005, "系统内部错误", err)
}

// resolveDuplicate 并发同幂等键提交时回查已存在记录，返回首次创建的 taskId。
// 若首次回查未命中（对方事务尚未提交），短退避后重试一次。
func (s *todoTaskServiceImpl) resolveDuplicate(ctx context.Context, identity UserIdentity, requestID string) (CreateTaskResponse, error) {
	existing, err := s.idemRepo.GetByIdempotentKey(ctx, identity.TenantID, identity.UserID, requestID)
	if errors.Is(err, repo.ErrNotFound) {
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return CreateTaskResponse{}, model.NewAppError(model.ResultTodo005, "系统内部错误", ctx.Err())
		case <-timer.C:
		}
		existing, err = s.idemRepo.GetByIdempotentKey(ctx, identity.TenantID, identity.UserID, requestID)
	}
	if err != nil {
		return CreateTaskResponse{}, model.NewAppError(model.ResultTodo005, "系统内部错误", err)
	}
	return CreateTaskResponse{TaskID: existing.TaskID}, nil
}

func validateTitle(title string) error {
	if title == "" || len([]rune(title)) > model.MaxTaskTitleLen {
		return model.NewAppError(model.ResultTodo001, "事项名称为空或超长", nil)
	}
	return nil
}

func validateDesc(desc string) error {
	if len([]rune(desc)) > model.MaxTaskDescLen {
		return model.NewAppError(model.ResultTodo002, "事项描述超长", nil)
	}
	return nil
}

func validateRequestID(requestID string) error {
	if requestID == "" || len(requestID) > model.MaxRequestIDLen || !requestIDPattern.MatchString(requestID) {
		return model.NewAppError(model.ResultTodo003, "幂等键缺失或格式非法", nil)
	}
	return nil
}
