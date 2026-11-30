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
 *
 * <p>多副本部署时各副本独立计数，实际放行阈值为「单副本阈值 × 副本数」；
 * 如需全局精确阈值，须接入 Redis 实现，并按副本数均分配置值
 * （即配置值 = 目标全局阈值 / 副本数）。</p>
 */
@Primary
@Component
public class LocalRateLimitClient implements RateLimitClient {

    private final Clock clock;

    private final Map<String, Deque<Long>> windows = new ConcurrentHashMap<>();

    /**
     * 默认使用 UTC 时钟：滑动窗口只依赖毫秒时间戳，显式指定时区可避免
     * 依赖部署机 JVM 默认时区（M016 / G14.4）。
     */
    public LocalRateLimitClient() {
        this(Clock.systemUTC());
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
