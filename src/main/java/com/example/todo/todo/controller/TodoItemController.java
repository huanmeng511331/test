package com.example.todo.todo.controller;

import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import com.example.todo.common.ApiResponse;
import com.example.todo.common.BizException;
import com.example.todo.common.ErrorCode;
import com.example.todo.common.RateLimiter;
import com.example.todo.common.UserContext;
import com.example.todo.common.UserContextHolder;
import com.example.todo.todo.model.dto.CreateTodoItemRequest;
import com.example.todo.todo.model.dto.TodoItemVO;
import com.example.todo.todo.model.entity.TodoItemDO;
import com.example.todo.todo.service.TodoItemService;

/**
 * 待办事项控制器（oneapi）。
 */
@RestController
@RequestMapping("/api/todo/item")
public class TodoItemController {

    private final TodoItemService todoItemService;
    private final RateLimiter rateLimiter;

    public TodoItemController(TodoItemService todoItemService, RateLimiter rateLimiter) {
        this.todoItemService = todoItemService;
        this.rateLimiter = rateLimiter;
    }

    /**
     * W01 新增待办事项。
     */
    @PostMapping("/create")
    public ApiResponse<TodoItemVO> create(@RequestBody CreateTodoItemRequest request) {
        UserContext context = UserContextHolder.get();
        if (context == null) {
            throw new BizException(ErrorCode.COMMON_001);
        }
        if (!rateLimiter.tryAcquire(context.ownerId())) {
            throw new BizException(ErrorCode.COMMON_003);
        }
        TodoItemDO todoItem = todoItemService.createTodoItem(context, request);
        return ApiResponse.ok(toVO(todoItem));
    }

    private TodoItemVO toVO(TodoItemDO todoItem) {
        TodoItemVO vo = new TodoItemVO();
        vo.setId(todoItem.getId());
        vo.setTitle(todoItem.getTitle());
        vo.setDescription(todoItem.getDescription());
        vo.setStatus(todoItem.getStatus());
        vo.setGmtCreate(todoItem.getGmtCreate());
        return vo;
    }
}
