package com.dtazziboot.todo.mapper;

import com.dtazziboot.todo.model.entity.TodoItemDO;
import org.apache.ibatis.annotations.Mapper;
import org.apache.ibatis.annotations.Param;

import java.time.LocalDateTime;

/**
 * 待办事项数据访问接口。
 */
@Mapper
public interface TodoItemMapper {

    /**
     * 新增待办事项，成功后回填主键 id。
     *
     * @param todoItem 待办事项数据对象
     * @return 影响行数
     */
    int insert(TodoItemDO todoItem);

    /**
     * 查询创建人在短窗内相同内容的待办记录，用于内容防重。
     *
     * @param tenantId    租户标识
     * @param creatorId   创建人标识
     * @param name        事项名称
     * @param description 事项描述
     * @param sinceTime   查询起始时间
     * @return 命中的待办记录，未命中返回 null
     */
    TodoItemDO selectRecentDuplicate(@Param("tenantId") String tenantId,
                                     @Param("creatorId") String creatorId,
                                     @Param("name") String name,
                                     @Param("description") String description,
                                     @Param("sinceTime") LocalDateTime sinceTime);

    /**
     * 按创建人与请求标识查询已创建的待办记录，用于请求级幂等。
     *
     * @param tenantId  租户标识
     * @param creatorId 创建人标识
     * @param requestId 客户端幂等请求标识
     * @return 命中的待办记录，未命中返回 null
     */
    TodoItemDO selectByRequestId(@Param("tenantId") String tenantId,
                                 @Param("creatorId") String creatorId,
                                 @Param("requestId") String requestId);
}
