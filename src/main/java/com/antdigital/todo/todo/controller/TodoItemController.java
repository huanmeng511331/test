package com.antdigital.todo.todo.controller;

import com.antdigital.todo.common.api.ApiResult;
import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.context.InvokerContextHolder;
import com.antdigital.todo.todo.model.dto.CreateTodoItemCmd;
import com.antdigital.todo.todo.model.vo.TodoItemVO;
import com.antdigital.todo.todo.service.TodoItemService;
import com.antdigital.todo.todo.support.TodoCreateRateLimiter;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项 oneapi 控制器（系分 W01）。
 *
 * <p>仅做入参基础校验、限流与结果封装，业务规则下沉到 Service。</p>
 *
 * @author AiWork
 */
@RestController
@RequestMapping("/api/todo/item")
public class TodoItemController {

    private final TodoItemService todoItemService;

    private final TodoCreateRateLimiter todoCreateRateLimiter;

    public TodoItemController(TodoItemService todoItemService, TodoCreateRateLimiter todoCreateRateLimiter) {
        this.todoItemService = todoItemService;
        this.todoCreateRateLimiter = todoCreateRateLimiter;
    }

    /**
     * 新增待办事项。
     *
     * @param cmd 创建入参
     * @return 创建结果，包含事项 ID 与回显字段
     */
    @PostMapping("/create")
    public ApiResult<TodoItemVO> createTodoItem(@Valid @RequestBody CreateTodoItemCmd cmd) {
        InvokerContext invoker = InvokerContextHolder.getRequired();
        todoCreateRateLimiter.acquire(invoker);
        return ApiResult.success(todoItemService.createTodoItem(cmd, invoker));
    }
}
