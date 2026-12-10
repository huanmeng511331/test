package com.antdigital.todo.todo.repository;

import com.antdigital.todo.todo.model.entity.TodoItemDO;

/**
 * 待办事项数据访问接口（系分 S02 / S03）。
 *
 * @author AiWork
 */
public interface TodoItemRepository {

    /**
     * 按幂等键查询待办事项（系分 S02）。
     *
     * @param tenantId  租户标识
     * @param requestId 幂等键
     * @return 命中记录；未命中返回 null
     */
    TodoItemDO queryByRequestId(String tenantId, String requestId);

    /**
     * 写入待办事项（系分 S03）。
     *
     * @param record 待办事项记录，插入后回填主键
     * @return 影响行数
     */
    int insert(TodoItemDO record);
}
