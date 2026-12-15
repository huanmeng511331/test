package service

import "context"

// CreateTaskRequest 创建待办事项业务入参。
type CreateTaskRequest struct {
	TaskTitle string
	TaskDesc  string
	RequestID string
}

// CreateTaskResponse 创建待办事项业务出参。
type CreateTaskResponse struct {
	TaskID int64
}

// TodoTaskService 待办事项业务服务。
type TodoTaskService interface {
	// CreateTask 校验入参、处理幂等并落库待办事项。
	CreateTask(ctx context.Context, req CreateTaskRequest) (CreateTaskResponse, error)
}
