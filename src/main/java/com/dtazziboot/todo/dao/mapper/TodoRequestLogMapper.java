package com.dtazziboot.todo.dao.mapper;

import com.dtazziboot.todo.dao.entity.TodoRequestLogDO;
import org.apache.ibatis.annotations.Mapper;
import org.apache.ibatis.annotations.Param;

/**
 * 幂等请求记录数据访问接口
 *
 * @author AiWork
 * @date 2026/12/14
 */
@Mapper
public interface TodoRequestLogMapper {

    /**
     * 新增幂等记录，唯一键冲突时抛出 {@link org.springframework.dao.DuplicateKeyException}
     *
     * @param requestLog 幂等记录
     * @return 影响行数
     */
    int insert(TodoRequestLogDO requestLog);

    /**
     * 按幂等键查询记录
     *
     * @param tenantId  租户 ID
     * @param ownerId   归属人用户 ID
     * @param requestId 幂等键
     * @return 幂等记录，不存在返回 null
     */
    TodoRequestLogDO selectByRequestId(@Param("tenantId") Long tenantId,
                                       @Param("ownerId") Long ownerId,
                                       @Param("requestId") String requestId);
}
