package com.dtazziboot.todo.api.controller;

import com.dtazziboot.todo.api.request.CreateTodoItemRequest;
import com.dtazziboot.todo.common.constant.ErrorCode;
import com.dtazziboot.todo.common.constant.TodoConst;
import com.dtazziboot.todo.common.context.OperatorContext;
import com.dtazziboot.todo.common.context.OperatorContextHolder;
import com.dtazziboot.todo.common.exception.BusinessException;
import com.dtazziboot.todo.common.model.ApiResponse;
import com.dtazziboot.todo.model.vo.TodoItemVO;
import com.dtazziboot.todo.service.TodoItemService;
import jakarta.validation.Valid;
import org.springframework.core.env.Environment;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项 OpenAPI 控制器
 *
 * @author AiWork
 * @date 2026/12/14
 */
@RestController
@RequestMapping("/openapi/todo/item")
public class TodoItemController {

    private final TodoItemService todoItemService;

    /**
     * 环境配置：应急开关按请求实时读取，配置中心推送后秒级生效
     */
    private final Environment environment;

    /**
     * 构造待办控制器
     *
     * @param todoItemService 待办领域服务
     * @param environment     环境配置
     */
    public TodoItemController(TodoItemService todoItemService,
                              Environment environment) {
        this.todoItemService = todoItemService;
        this.environment = environment;
    }

    /**
     * O01 新增待办事项
     *
     * @param request 创建请求
     * @return 统一响应，data 为待办视图对象
     */
    @PostMapping("/create")
    public ApiResponse<TodoItemVO> createTodoItem(@Valid @RequestBody CreateTodoItemRequest request) {
        if (!isCreateEnabled()) {
            throw new BusinessException(ErrorCode.SYSTEM_002);
        }
        return ApiResponse.success(todoItemService.createTodoItemWithConflictRetry(request, currentOperator()));
    }

    /**
     * O02 查询待办事项详情
     *
     * @param id 待办 ID，必须为正整数
     * @return 统一响应，data 为待办视图对象
     */
    @GetMapping("/get")
    public ApiResponse<TodoItemVO> getTodoItem(@RequestParam(value = "id", required = false) Long id) {
        return ApiResponse.success(todoItemService.getTodoItemById(id, currentOperator()));
    }

    /**
     * 读取创建接口应急开关（G17.1：每次请求实时读取，无需重启）
     *
     * @return true 表示创建接口可用
     */
    private boolean isCreateEnabled() {
        return Boolean.TRUE.equals(
                environment.getProperty(TodoConst.CREATE_ENABLED_KEY, Boolean.class, Boolean.TRUE));
    }

    /**
     * 从请求上下文获取操作人，缺失视为登录态失效
     *
     * @return 操作人上下文
     */
    private OperatorContext currentOperator() {
        OperatorContext operator = OperatorContextHolder.get();
        if (operator == null) {
            throw new BusinessException(ErrorCode.AUTH_001);
        }
        return operator;
    }
}
