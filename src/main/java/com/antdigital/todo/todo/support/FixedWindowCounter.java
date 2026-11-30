package com.antdigital.todo.todo.support;

import java.util.concurrent.atomic.AtomicReference;
import java.util.function.LongSupplier;

/**
 * 固定窗口计数器：单窗口内计数不超过阈值即放行。
 *
 * <p>无锁实现，基于 CAS 更新窗口状态，适用于应用内单机限流。</p>
 *
 * @author AiWork
 */
public class FixedWindowCounter {

    /** 窗口时长（毫秒）。 */
    private static final long WINDOW_MILLIS = 1000L;

    private final int limit;

    private final LongSupplier timeSupplier;

    private final AtomicReference<WindowState> state = new AtomicReference<>(new WindowState(0L, 0));

    public FixedWindowCounter(int limit) {
        this(limit, System::currentTimeMillis);
    }

    FixedWindowCounter(int limit, LongSupplier timeSupplier) {
        this.limit = limit;
        this.timeSupplier = timeSupplier;
    }

    /**
     * 尝试获取一次通行额度。
     *
     * @return true 表示放行；false 表示超出阈值
     */
    public boolean tryAcquire() {
        if (limit <= 0) {
            return true;
        }
        long now = timeSupplier.getAsLong();
        long currentWindowStart = now / WINDOW_MILLIS * WINDOW_MILLIS;
        while (true) {
            WindowState current = state.get();
            if (current.windowStart() != currentWindowStart) {
                if (state.compareAndSet(current, new WindowState(currentWindowStart, 1))) {
                    return true;
                }
                continue;
            }
            if (current.count() >= limit) {
                return false;
            }
            if (state.compareAndSet(current, new WindowState(currentWindowStart, current.count() + 1))) {
                return true;
            }
        }
    }

    /**
     * 当前窗口起始时间，用于清理过期计数器。
     *
     * @return 窗口起始毫秒时间戳
     */
    long currentWindowStart() {
        return state.get().windowStart();
    }

    /**
     * 窗口状态快照。
     *
     * @param windowStart 窗口起始毫秒时间戳
     * @param count       窗口内计数
     */
    private record WindowState(long windowStart, int count) {
    }
}
