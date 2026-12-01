package com.dtazziboot.todo.support.ratelimit;

/**
 * 创建接口限流器：按用户维度统计每分钟创建次数
 *
 * @author AiWork
 * @date 2026/12/01
 */
public interface RateLimiter {

    /**
     * 尝试获取一次创建许可
     *
     * @param tenantId 租户标识
     * @param userId   用户标识
     * @return true 表示放行，false 表示超过阈值
     */
    boolean tryAcquire(long tenantId, String userId);
}
