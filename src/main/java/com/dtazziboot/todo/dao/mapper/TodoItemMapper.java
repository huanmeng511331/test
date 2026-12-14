package com.dtazziboot.todo.dao.mapper;

import com.dtazziboot.todo.dao.entity.TodoItemDO;
import org.apache.ibatis.annotations.Mapper;
import org.apache.ibatis.annotations.Param;

/**
 * 待办事项数据访问接口
 *
 * @author AiWork
 * @date 2026/12/14
 */
@Mapper
public interface TodoItemMapper {

    /**
     * 新增待办事项，自增主键回填到入参 id
     *
     * @param todoItem 待办记录，tenantId/ownerId/title/description/status/requestId/version/isDeleted 必填
     * @return 影响行数
     */
    int insert(TodoItemDO todoItem);

    /**
     * 按主键 + 租户 + 归属人查询未删除待办（水平权限强制过滤）
     *
     * @param id       待办 ID
     * @param tenantId 租户 ID
     * @param ownerId  归属人用户 ID
     * @return 待办记录，不存在或越权返回 null
     */
    TodoItemDO selectByIdAndOwner(@Param("id") Long id,
                                  @Param("tenantId") Long tenantId,
                                  @Param("ownerId") Long ownerId);
}
