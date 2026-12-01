package com.example.todo.controller;

import com.example.todo.common.result.Result;
import com.example.todo.model.dto.TodoCreateRequest;
import com.example.todo.model.dto.TodoCreateResult;
import com.example.todo.service.TodoService;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项控制器，提供 oneapi REST 接口
 *
 * @author AiWork
 * @date 2026/12/01
 */
@RestController
@RequestMapping("/api/todo")
public class TodoController {

    private final TodoService todoService;

    public TodoController(TodoService todoService) {
        this.todoService = todoService;
    }

    /**
     * 新增待办事项
     *
     * @param request 新增待办事项请求
     * @return 创建结果
     */
    @PostMapping("/create")
    public Result<TodoCreateResult> create(@Valid @RequestBody TodoCreateRequest request) {
        return Result.success(todoService.createTodo(request));
    }
}
