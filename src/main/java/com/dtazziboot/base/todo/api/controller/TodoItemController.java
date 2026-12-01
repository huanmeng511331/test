package com.dtazziboot.base.todo.api.controller;

import com.dtazziboot.base.common.exception.BizException;
import com.dtazziboot.base.common.model.ApiResponse;
import com.dtazziboot.base.todo.constant.TodoErrorCodeEnum;
import com.dtazziboot.base.todo.constant.TodoItemConsts;
import com.dtazziboot.base.todo.service.TodoService;
import com.dtazziboot.base.todo.service.dto.TodoCreateRequest;
import com.dtazziboot.base.todo.service.dto.TodoCreateResult;
import org.apache.commons.lang3.StringUtils;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 待办事项 Web 接口（oneapi）：本期仅提供 W01 创建待办事项
 *
 * @author AiWork
 * @date 2026/12/01
 */
@RestController
@RequestMapping("/api/todo/items")
public class TodoItemController {

    private final TodoService todoService;

    public TodoItemController(TodoService todoService) {
        this.todoService = todoService;
    }

    /**
     * W01 创建待办事项：为当前登录用户新增一条个人待办
     *
     * @param request 创建请求（name 必填，description 选填）
     * @return 统一出参，data.id 为新建记录ID
     */
    @PostMapping
    public ApiResponse<TodoCreateResult> createTodo(@RequestBody TodoCreateRequest request) {
        checkCreateRequest(request);
        return ApiResponse.ok(todoService.createTodo(request));
    }

    /**
     * 基本参数校验（系分时序：Ctrl 层完成 R01/R02）
     * R01：name trim 后非空且不超过 64 字符；R02：description trim 后不超过 512 字符
     */
    private void checkCreateRequest(TodoCreateRequest request) {
        String name = StringUtils.trimToEmpty(request.getName());
        if (StringUtils.isEmpty(name)) {
            throw new BizException(TodoErrorCodeEnum.NAME_REQUIRED);
        }
        if (name.length() > TodoItemConsts.NAME_MAX_LEN) {
            throw new BizException(TodoErrorCodeEnum.NAME_TOO_LONG);
        }
        String description = StringUtils.trimToEmpty(request.getDescription());
        if (description.length() > TodoItemConsts.DESC_MAX_LEN) {
            throw new BizException(TodoErrorCodeEnum.DESCRIPTION_TOO_LONG);
        }
    }
}
