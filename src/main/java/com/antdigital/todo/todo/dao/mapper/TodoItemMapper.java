package com.antdigital.todo.todo.dao.mapper;

import com.antdigital.todo.todo.model.entity.TodoItemDO;
import org.apache.ibatis.annotations.Param;

/**
 * 待办事项 Mapper，SQL 见 {@code resources/mapper/TodoItemMapper.xml}。
 *
 * @author AiWork
 */
public interface TodoItemMapper {

    /**
     * 按租户 + 幂等键查询未删除记录。
     *
     * @param tenantId  租户标识
     * @param requestId 幂等键
     * @return 命中记录；未命中返回 null
     */
    TodoItemDO selectByRequestId(@Param("tenantId") String tenantId, @Param("requestId") String requestId);

    /**
     * 插入待办事项。
     *
     * @param record 待办事项记录，插入后回填主键
     * @return 影响行数
     */
    int insert(TodoItemDO record);
}
