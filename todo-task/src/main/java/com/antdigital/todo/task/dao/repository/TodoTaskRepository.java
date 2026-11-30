package com.antdigital.todo.task.dao.repository;

import com.antdigital.todo.task.model.entity.TodoTaskDO;

/**
 * 待办事项仓储。
 */
public interface TodoTaskRepository {

    /**
     * 插入一条待办记录。
     *
     * @param todoTaskDO 待办数据对象
     * @return 自增主键
     */
    Long insert(TodoTaskDO todoTaskDO);

    /**
     * 按幂等键查询待办记录。
     *
     * @param tenantId  租户 ID
     * @param creatorId 创建人 ID
     * @param requestId 请求幂等标识
     * @return 待办记录，不存在时返回 {@code null}
     */
    TodoTaskDO selectByRequestId(String tenantId, String creatorId, String requestId);
}
