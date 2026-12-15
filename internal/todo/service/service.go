package service

import (
	"context"

	"todo-service/internal/todo/model"
)

// TodoService 待办业务接口。
type TodoService interface {
	// CreateTodo 创建待办事项（S01）。
	CreateTodo(ctx context.Context, req model.CreateTodoRequest) (*model.CreateTodoResponse, error)
}
