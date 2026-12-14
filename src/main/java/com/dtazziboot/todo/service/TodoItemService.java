package com.dtazziboot.todo.service;

import com.dtazziboot.todo.api.request.CreateTodoItemRequest;
import com.dtazziboot.todo.common.context.OperatorContext;
import com.dtazziboot.todo.model.vo.TodoItemVO;

/**
 * 待办事项领域服务
 *
 * @author AiWork
 * @date 2026/12/14
 */
public interface TodoItemService {

    /**
     * 创建待办事项：校验入参、处理幂等、落库并返回结果
     *
     * @param request  创建请求
     * @param operator 操作人上下文（owner/tenant 来源，禁止取自请求体）
     * @return 待办视图对象，duplicated=true 表示命中幂等返回历史结果
     */
    TodoItemVO createTodoItem(CreateTodoItemRequest request, OperatorContext operator);

    /**
     * 创建待办事项（带并发幂等冲突回读）
     *
     * <p>与 {@link #createTodoItem} 的差异：同 requestId 并发提交触发唯一键冲突时，
     * 本地事务先整体回滚，再以独立只读事务回读首次创建结果并返回 duplicated=true，
     * 不向调用方抛出 500。</p>
     *
     * @param request  创建请求
     * @param operator 操作人上下文
     * @return 待办视图对象，duplicated=true 表示并发冲突后命中首次结果
     */
    TodoItemVO createTodoItemWithConflictRetry(CreateTodoItemRequest request, OperatorContext operator);

    /**
     * 按待办 ID 查询本人待办详情（水平权限强制过滤）
     *
     * @param id       待办 ID，必须为正整数
     * @param operator 操作人上下文
     * @return 待办视图对象
     */
    TodoItemVO getTodoItemById(Long id, OperatorContext operator);
}
