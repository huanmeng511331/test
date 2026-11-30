package com.antdigital.todo.common.ratelimit;

import org.springframework.context.annotation.Primary;
import org.springframework.stereotype.Component;

import java.time.Clock;
import java.util.ArrayDeque;
import java.util.Deque;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/**
 * 本地滑动窗口限流实现（Redis 不可用时的降级路径）。
 *
 * <p>计数键为「租户 + 用户」维度，单实例独立计数；不追求跨实例精确性，
 * 因为限流属保护性措施而非正确性约束。</p>
 */
@Primary
@Component
public class LocalRateLimitClient implements RateLimitClient {

    private final Clock clock;

    private final Map<String, Deque<Long>> windows = new ConcurrentHashMap<>();

    public LocalRateLimitClient() {
        this(Clock.systemDefaultZone());
    }

    public LocalRateLimitClient(Clock clock) {
        this.clock = clock;
    }

    @Override
    public boolean tryAcquire(String key, int limit, int windowSeconds) {
        long now = clock.millis();
        long windowStart = now - windowSeconds * 1000L;
        Deque<Long> hits = windows.computeIfAbsent(key, ignoredKey -> new ArrayDeque<>());
        synchronized (hits) {
            while (!hits.isEmpty() && hits.peekFirst() <= windowStart) {
                hits.pollFirst();
            }
            if (hits.size() >= limit) {
                return false;
            }
            hits.addLast(now);
            return true;
        }
    }
}
