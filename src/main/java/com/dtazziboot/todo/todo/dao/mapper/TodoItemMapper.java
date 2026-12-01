package com.dtazziboot.todo.todo.dao.mapper;

import com.dtazziboot.todo.todo.dao.entity.TodoItemDO;
import org.apache.ibatis.annotations.Mapper;
import org.apache.ibatis.annotations.Param;

/**
 * 待办事项数据访问接口
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Mapper
public interface TodoItemMapper {

    /**
     * 插入一条待办事项
     *
     * @param record 待办事项数据对象
     * @return 影响行数
     */
    int insert(TodoItemDO record);

    /**
     * 按租户、用户与幂等键查询待办事项
     *
     * @param tenantId  租户标识
     * @param userId    用户标识
     * @param requestId 幂等键
     * @return 待办事项，不存在时返回 null
     */
    TodoItemDO selectByRequestId(@Param("tenantId") long tenantId,
                                 @Param("userId") String userId,
                                 @Param("requestId") String requestId);

    /**
     * 按租户、用户与业务主键查询待办事项
     *
     * @param tenantId 租户标识
     * @param userId   用户标识
     * @param itemId   业务主键
     * @return 待办事项，不存在时返回 null
     */
    TodoItemDO selectByItemId(@Param("tenantId") long tenantId,
                              @Param("userId") String userId,
                              @Param("itemId") long itemId);

    /**
     * 探活查询：校验数据库连通性
     *
     * @return 恒为 1
     */
    int ping();
}
