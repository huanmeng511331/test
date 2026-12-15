package com.example.todo.common;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;

import org.springframework.stereotype.Component;

/**
 * 单用户固定窗口限流：每秒最多 10 次创建请求（规则 R08）。
 *
 * <p>限流窗口为进程内内存实现，按部署副本数折算单实例额度：
 * 单实例阈值 = maxRequestsPerSecond / instanceCount（向上取整）。
 */
@Component
public class RateLimiter {

    private static final long WINDOW_MILLIS = 1000L;
    private static final long WINDOW_EXPIRE_MILLIS = 60_000L;

    private final Map<Long, Window> windows = new ConcurrentHashMap<>();
    private final int maxRequestsPerWindow;

    public RateLimiter(TodoProperties todoProperties) {
        TodoProperties.RateLimit rateLimit = todoProperties.getRateLimit();
        int instances = Math.max(1, rateLimit.getInstanceCount());
        int perInstance = Math.max(1, rateLimit.getMaxRequestsPerSecond() / instances);
        this.maxRequestsPerWindow = perInstance;
    }

    /**
     * 尝试为指定用户获取一次创建配额。
     *
     * @param ownerId 用户ID
     * @return 获取成功返回 true，超限返回 false
     */
    public boolean tryAcquire(Long ownerId) {
        long now = System.currentTimeMillis();
        if (windows.size() > 10_000) {
            windows.entrySet().removeIf(entry -> now - entry.getValue().lastAccessMillis > WINDOW_EXPIRE_MILLIS);
        }
        Window window = windows.computeIfAbsent(ownerId, key -> new Window(now));
        synchronized (window) {
            window.lastAccessMillis = now;
            if (now - window.startMillis >= WINDOW_MILLIS) {
                window.startMillis = now;
                window.count.set(0);
            }
            return window.count.incrementAndGet() <= maxRequestsPerWindow;
        }
    }

    private static final class Window {
        private long startMillis;
        private long lastAccessMillis;
        private final AtomicInteger count = new AtomicInteger();

        private Window(long startMillis) {
            this.startMillis = startMillis;
            this.lastAccessMillis = startMillis;
        }
    }
}
