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
     * <p>唯一键冲突（并发同幂等键）时直接抛出 {@code DuplicateKeyException}，
     * 由调用方在事务回滚后以只读方式回读首次创建结果；本方法不吞异常，
     * 避免当前事务被标记 rollback-only 后继续读写。</p>
     *
     * @param tenantId  租户 ID
     * @param ownerId   归属人用户 ID
     * @param requestId 幂等键（非空）
     * @param itemId    首次创建成功的待办 ID
     * @throws org.springframework.dao.DuplicateKeyException 唯一键冲突（并发同幂等键）
     */
    void register(Long tenantId, Long ownerId, String requestId, Long itemId);
}
