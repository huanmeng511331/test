package com.dtazziboot.todo.todo.service;

import com.dtazziboot.todo.support.identity.UserContext;
import com.dtazziboot.todo.todo.api.request.TodoCreateRequest;
import com.dtazziboot.todo.todo.model.dto.TodoCreateResult;

/**
 * 待办事项业务服务
 *
 * @author AiWork
 * @date 2026/12/01
 */
public interface TodoService {

    /**
     * 当前登录用户创建一条待办事项
     *
     * @param request     创建入参
     * @param userContext 当前登录用户（租户与创建人一律以其为准）
     * @return 创建结果；同一幂等键重复请求时返回首次结果且 duplicated=true
     */
    TodoCreateResult create(TodoCreateRequest request, UserContext userContext);
}
