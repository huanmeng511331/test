package com.dtazziboot.todo.service;

import com.dtazziboot.todo.dao.entity.TodoRequestLogDO;

/**
 * 幂等键支撑服务
 *
 * @author AiWork
 * @date 2026/12/14
 */
public interface TodoRequestLogService {

    /**
     * 按幂等键查询记录
     *
     * @param tenantId  租户 ID
     * @param ownerId   归属人用户 ID
     * @param requestId 幂等键（非空）
     * @return 幂等记录，不存在返回 null
     */
    TodoRequestLogDO queryByRequestId(Long tenantId, Long ownerId, String requestId);

    /**
     * 登记幂等键
     *
     * @param tenantId  租户 ID
     * @param ownerId   归属人用户 ID
     * @param requestId 幂等键（非空）
     * @param itemId    首次创建成功的待办 ID
     * @return true 登记成功；false 唯一键冲突（并发同幂等键）
     */
    boolean register(Long tenantId, Long ownerId, String requestId, Long itemId);
}
