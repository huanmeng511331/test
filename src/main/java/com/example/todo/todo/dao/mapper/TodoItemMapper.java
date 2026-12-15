package com.example.todo.todo.dao.mapper;

import org.apache.ibatis.annotations.Mapper;
import org.apache.ibatis.annotations.Param;

import com.example.todo.todo.model.entity.TodoItemDO;

/**
 * 待办事项数据访问层。
 */
@Mapper
public interface TodoItemMapper {

    /**
     * 插入待办事项，回填自增主键。
     */
    int insert(TodoItemDO todoItem);

    /**
     * 按租户 + 用户 + 幂等键查询待办事项。
     */
    TodoItemDO selectByIdemKey(@Param("tenantId") Long tenantId,
                               @Param("ownerId") Long ownerId,
                               @Param("idemKey") String idemKey);
}
