package com.dtazziboot.todo.service;

import com.dtazziboot.todo.model.dto.TodoItemCreateRequest;
import com.dtazziboot.todo.model.dto.TodoItemCreateResponse;

/**
 * 待办事项服务接口（内部接口 S01）。
 */
public interface TodoItemService {

    /**
     * 创建一条待办事项。
     *
     * @param request 新增待办事项入参
     * @return 创建结果（回显事项名称与描述）
     */
    TodoItemCreateResponse create(TodoItemCreateRequest request);
}
