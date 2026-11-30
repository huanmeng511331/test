package com.antdigital.todo.todo.support;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.LongAdder;

/**
 * 创建待办事项埋点（系分 R10 / 7.1）。
 *
 * <p>记录结果码、耗时与幂等命中标记；埋点失败不影响主流程。日志不输出事项描述原文。</p>
 *
 * @author AiWork
 */
@Component
public class TodoCreateMetrics {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoCreateMetrics.class);

    /** 幂等命中计数的键。 */
    public static final String KEY_IDEMPOTENT_HIT = "idempotent_hit";

    private final Map<String, LongAdder> counters = new ConcurrentHashMap<>();

    /**
     * 上报一次创建请求的埋点。
     *
     * @param resultCode    结果码，成功为 OK，失败为错误码
     * @param costMillis    耗时（毫秒）
     * @param idempotentHit 是否为幂等命中
     */
    public void record(String resultCode, long costMillis, boolean idempotentHit) {
        try {
            counters.computeIfAbsent(resultCode, key -> new LongAdder()).increment();
            if (idempotentHit) {
                counters.computeIfAbsent(KEY_IDEMPOTENT_HIT, key -> new LongAdder()).increment();
            }
            LOGGER.info("todo_create_total result={}, cost={}ms, idempotentHit={}",
                    resultCode, costMillis, idempotentHit);
        } catch (Throwable throwable) {
            LOGGER.warn("todo create metrics failed, result={}", resultCode, throwable);
        }
    }

    /**
     * 读取指定结果码的累计次数，供运维巡检与测试断言使用。
     *
     * @param key 结果码或 {@link #KEY_IDEMPOTENT_HIT}
     * @return 累计次数，未记录时返回 0
     */
    public long count(String key) {
        LongAdder adder = counters.get(key);
        return adder == null ? 0L : adder.sum();
    }
}
