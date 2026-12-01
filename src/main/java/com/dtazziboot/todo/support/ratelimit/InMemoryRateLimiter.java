package com.dtazziboot.todo.support.ratelimit;

import java.util.Iterator;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicLong;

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
     * 过期窗口淘汰间隔（采样次数）
     */
    private static final long EVICT_INTERVAL_TIMES = 200L;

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
     * 采样计数器，用于周期性淘汰过期窗口，防止容器无界增长
     */
    private final AtomicLong accessCounter = new AtomicLong();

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
        evictStaleWindows(currentWindowKey);
        String key = tenantId + ":" + userId;
        Window window = windows.compute(key, (k, existing) -> {
            if (existing == null || existing.windowKey() != currentWindowKey) {
                return new Window(new AtomicInteger(0), currentWindowKey);
            }
            return existing;
        });
        return window.count().incrementAndGet() <= maxPerMinute;
    }

    /**
     * 周期性淘汰上一窗口及更早的条目，避免长期运行内存持续增长
     *
     * @param currentWindowKey 当前窗口标识
     */
    private void evictStaleWindows(long currentWindowKey) {
        if (accessCounter.incrementAndGet() % EVICT_INTERVAL_TIMES != 0) {
            return;
        }
        Iterator<Map.Entry<String, Window>> iterator = windows.entrySet().iterator();
        while (iterator.hasNext()) {
            Window window = iterator.next().getValue();
            if (window.windowKey() < currentWindowKey) {
                iterator.remove();
            }
        }
    }
}
