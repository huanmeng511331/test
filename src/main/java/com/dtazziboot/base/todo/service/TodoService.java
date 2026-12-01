package com.dtazziboot.base.todo.service;

import com.dtazziboot.base.todo.service.dto.TodoCreateRequest;
import com.dtazziboot.base.todo.service.dto.TodoCreateResult;

/**
 * 待办服务：本期最小闭环仅支持新增待办事项（系分 4.3 内部接口 S01）
 *
 * @author AiWork
 * @date 2026/12/01
 */
public interface TodoService {

    /**
     * 创建待办事项
     * 归属（租户/创建人）由服务端从登录态注入；入参 trim 后存储；
     * Web 层已完成 R01/R02 参数校验，服务层内不做重复校验
     *
     * @param request 创建请求（name 必填，description 选填）
     * @return 创建结果（含记录ID）
     */
    TodoCreateResult createTodo(TodoCreateRequest request);
}
