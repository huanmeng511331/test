package com.antdigital.todo.task.service;

import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.vo.TodoTaskVO;

/**
 * 待办事项服务。
 */
public interface TodoTaskService {

    /**
     * 创建一条待办事项。
     *
     * @param cmd      创建命令（已解析幂等标识、已校验规范化前由本方法负责）
     * @param operator 操作人上下文，创建人与租户唯一来源
     * @return 创建结果（完整记录回显）
     */
    TodoTaskVO createTask(TodoTaskCreateCmd cmd, OperatorContext operator);
}
