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
     * <p>查询列与唯一索引 {@code uk_biz_todo_task_req(creator_id, request_id)} 严格一致，
     * 租户归属由调用方校验。</p>
     *
     * @param creatorId 创建人 ID
     * @param requestId 请求幂等标识
     * @return 待办记录，不存在时返回 {@code null}
     */
    TodoTaskDO selectByRequestId(@Param("creatorId") String creatorId,
                                 @Param("requestId") String requestId);
}
