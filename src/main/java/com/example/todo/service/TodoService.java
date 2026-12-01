package com.example.todo.service;

import com.example.todo.model.dto.TodoCreateRequest;
import com.example.todo.model.dto.TodoCreateResult;

/**
 * 待办事项业务服务接口
 *
 * @author AiWork
 * @date 2026/12/01
 */
public interface TodoService {

    /**
     * 创建待办事项
     *
     * @param request 新增待办事项请求
     * @return 创建结果，含新记录主键
     */
    TodoCreateResult createTodo(TodoCreateRequest request);
}
