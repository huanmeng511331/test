package com.example.todo.common;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;

import org.springframework.stereotype.Component;

/**
 * 单用户固定窗口限流：每秒最多 10 次创建请求（规则 R08）。
 */
@Component
public class RateLimiter {

    private static final int MAX_REQUESTS_PER_SECOND = 10;
    private static final long WINDOW_MILLIS = 1000L;

    private final Map<Long, Window> windows = new ConcurrentHashMap<>();

    public boolean tryAcquire(Long ownerId) {
        long now = System.currentTimeMillis();
        Window window = windows.computeIfAbsent(ownerId, key -> new Window(now));
        synchronized (window) {
            if (now - window.startMillis >= WINDOW_MILLIS) {
                window.startMillis = now;
                window.count.set(0);
            }
            return window.count.incrementAndGet() <= MAX_REQUESTS_PER_SECOND;
        }
    }

    private static final class Window {
        private long startMillis;
        private final AtomicInteger count = new AtomicInteger();

        private Window(long startMillis) {
            this.startMillis = startMillis;
        }
    }
}
