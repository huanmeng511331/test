package com.example.todo.todo.service;

import com.example.todo.common.UserContext;
import com.example.todo.todo.model.dto.CreateTodoItemRequest;
import com.example.todo.todo.model.entity.TodoItemDO;

/**
 * 待办事项领域服务。
 */
public interface TodoItemService {

    /**
     * 新增待办事项（S01）。
     *
     * @param context 登录态上下文（tenantId/ownerId），不信任前端入参
     * @param request 创建请求
     * @return 新建或幂等命中的待办事项
     */
    TodoItemDO createTodoItem(UserContext context, CreateTodoItemRequest request);
}
