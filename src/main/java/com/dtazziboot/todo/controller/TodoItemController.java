package com.dtazziboot.todo.controller;

import com.dtazziboot.todo.common.Result;
import com.dtazziboot.todo.model.dto.TodoItemCreateRequest;
import com.dtazziboot.todo.model.dto.TodoItemCreateResponse;
import com.dtazziboot.todo.service.TodoItemService;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项控制器（oneapi 接口 I01）。
 */
@RestController
@RequestMapping("/api/todo/item")
public class TodoItemController {

    private final TodoItemService todoItemService;

    public TodoItemController(TodoItemService todoItemService) {
        this.todoItemService = todoItemService;
    }

    /**
     * 新增待办事项。
     *
     * @param request 新增待办事项入参
     * @return 统一响应 {code, msg, data}
     */
    @PostMapping("/create")
    public Result<TodoItemCreateResponse> create(@Valid @RequestBody TodoItemCreateRequest request) {
        return Result.success(todoItemService.create(request));
    }
}
