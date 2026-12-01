package com.dtazziboot.todo.support.ratelimit;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

/**
 * 单机内存滑动窗口限流实现（Redis 不可用时的降级路径）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Component
public class InMemoryRateLimiter implements RateLimiter {

    /**
     * 统计窗口长度（毫秒）
     */
    private static final long WINDOW_MILLIS = 60_000L;

    /**
     * 单个用户窗口计数
     *
     * @param count      当前窗口内的次数
     * @param windowKey  窗口起始毫秒
     */
    private record Window(AtomicInteger count, long windowKey) {
    }

    /**
     * 用户维度窗口计数
     */
    private final Map<String, Window> windows = new ConcurrentHashMap<>();

    /**
     * 每分钟最大创建次数
     */
    private final int maxPerMinute;

    public InMemoryRateLimiter(@Value("${todo.create.max-per-minute:30}") int maxPerMinute) {
        this.maxPerMinute = maxPerMinute;
    }

    @Override
    public boolean tryAcquire(long tenantId, String userId) {
        long currentWindowKey = System.currentTimeMillis() / WINDOW_MILLIS;
        String key = tenantId + ":" + userId;
        Window window = windows.compute(key, (k, existing) -> {
            if (existing == null || existing.windowKey() != currentWindowKey) {
                return new Window(new AtomicInteger(0), currentWindowKey);
            }
            return existing;
        });
        return window.count().incrementAndGet() <= maxPerMinute;
    }
}
