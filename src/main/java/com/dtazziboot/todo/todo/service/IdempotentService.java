package com.dtazziboot.todo.todo.service;

import com.dtazziboot.todo.support.identity.UserContext;

/**
 * 幂等控制服务
 *
 * @author AiWork
 * @date 2026/12/01
 */
public interface IdempotentService {

    /**
     * 幂等占位：成功时返回已成功记录的业务主键
     *
     * @param userContext 当前用户
     * @param bizType     幂等业务类型
     * @param requestId   幂等键
     * @return 已成功的业务主键；首次请求或可重试（上次失败）时返回 null
     * @throws com.dtazziboot.todo.support.exception.BusinessException 重复请求处理中抛 TODO_007
     */
    Long acquire(UserContext userContext, String bizType, String requestId);

    /**
     * 幂等确认：将记录置为成功并写入业务主键，需与业务写操作同事务
     *
     * @param userContext 当前用户
     * @param bizType     幂等业务类型
     * @param requestId   幂等键
     * @param itemId      业务主键
     */
    void confirm(UserContext userContext, String bizType, String requestId, long itemId);

    /**
     * 幂等释放：将记录置为失败，独立事务提交以便主事务回滚后状态可见
     *
     * @param userContext 当前用户
     * @param bizType     幂等业务类型
     * @param requestId   幂等键
     * @param failCode    失败错误码
     */
    void release(UserContext userContext, String bizType, String requestId, String failCode);
}
