package com.antdigital.todo.todo.service;

import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.todo.model.dto.CreateTodoItemCmd;
import com.antdigital.todo.todo.model.vo.TodoItemVO;

/**
 * 待办事项服务（系分 S01）。
 *
 * @author AiWork
 */
public interface TodoItemService {

    /**
     * 创建待办事项：清洗入参、业务校验、幂等判定、落库并返回创建结果。
     *
     * @param cmd     创建入参
     * @param invoker 调用者上下文，租户与创建人取自登录态
     * @return 创建结果；幂等命中时返回首次创建的记录
     */
    TodoItemVO createTodoItem(CreateTodoItemCmd cmd, InvokerContext invoker);
}
