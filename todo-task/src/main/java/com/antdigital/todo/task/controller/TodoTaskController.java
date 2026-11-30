package com.antdigital.todo.task.controller;

import com.antdigital.todo.common.api.ApiResponse;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.context.OperatorContextResolver;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TodoTaskService;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项接口。
 *
 * <p>本期仅开放新增接口；入参的业务校验（必填、长度、内容过滤）由
 * {@code TodoTaskValidator} 负责，以便精确映射 {@code TODO_002}~{@code TODO_004}。</p>
 */
@RestController
@RequestMapping("/api/todo/task")
public class TodoTaskController {

    private final TodoTaskService todoTaskService;

    private final OperatorContextResolver operatorContextResolver;

    public TodoTaskController(TodoTaskService todoTaskService, OperatorContextResolver operatorContextResolver) {
        this.todoTaskService = todoTaskService;
        this.operatorContextResolver = operatorContextResolver;
    }

    /**
     * 新增待办事项。
     *
     * @param cmd 创建命令
     * @return 统一出参，{@code data} 为创建后的完整记录
     */
    @PostMapping("/create")
    public ApiResponse<TodoTaskVO> create(@Valid @RequestBody TodoTaskCreateCmd cmd) {
        OperatorContext operator = operatorContextResolver.current();
        return ApiResponse.ok(todoTaskService.createTask(cmd, operator));
    }
}
