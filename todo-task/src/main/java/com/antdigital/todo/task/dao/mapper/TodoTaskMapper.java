package com.antdigital.todo.task.dao.mapper;

import com.antdigital.todo.task.model.entity.TodoTaskDO;
import org.apache.ibatis.annotations.Mapper;
import org.apache.ibatis.annotations.Param;

/**
 * 待办事项表 {@code biz_todo_task} 的数据访问接口。
 */
@Mapper
public interface TodoTaskMapper {

    /**
     * 插入一条待办记录。
     *
     * @param todoTaskDO 待办数据对象
     * @return 影响行数
     */
    int insert(TodoTaskDO todoTaskDO);

    /**
     * 按幂等键查询待办记录。
     *
     * @param tenantId  租户 ID
     * @param creatorId 创建人 ID
     * @param requestId 请求幂等标识
     * @return 待办记录，不存在时返回 {@code null}
     */
    TodoTaskDO selectByRequestId(@Param("tenantId") String tenantId,
                                 @Param("creatorId") String creatorId,
                                 @Param("requestId") String requestId);
}
