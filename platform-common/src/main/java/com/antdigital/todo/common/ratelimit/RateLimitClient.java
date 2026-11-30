package com.antdigital.todo.common.ratelimit;

/**
 * 限流计数客户端。
 *
 * <p>抽象可替换实现：生产建议使用 Redis 滑动窗口，Redis 不可用时降级为本地计数。</p>
 */
public interface RateLimitClient {

    /**
     * 尝试获取一次配额。
     *
     * @param key           计数键
     * @param limit         窗口内最大次数
     * @param windowSeconds 窗口长度（秒）
     * @return 获取成功返回 {@code true}
     */
    boolean tryAcquire(String key, int limit, int windowSeconds);
}
