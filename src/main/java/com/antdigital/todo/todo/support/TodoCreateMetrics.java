package com.antdigital.todo.todo.support;

import io.micrometer.core.instrument.Counter;
import io.micrometer.core.instrument.DistributionSummary;
import io.micrometer.core.instrument.MeterRegistry;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;

/**
 * 创建待办事项埋点（系分 R10 / 6.5 / 7.1）。
 *
 * <p>结果码计数与耗时分布写入 Micrometer，经 {@code /actuator/prometheus} 暴露给监控系统，
 * 支撑成功率、P95 与 TODO_500 占比告警；埋点失败不影响主流程，日志不输出事项描述原文。</p>
 *
 * @author AiWork
 */
@Component
public class TodoCreateMetrics {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoCreateMetrics.class);

    /** 幂等命中计数的键。 */
    public static final String KEY_IDEMPOTENT_HIT = "idempotent_hit";

    /** 结果码标签名。 */
    private static final String TAG_RESULT = "result";

    /** 创建请求计数指标名。 */
    private static final String METRIC_TOTAL = "todo_create_total";

    /** 创建耗时指标名（毫秒）。 */
    private static final String METRIC_COST_MS = "todo_create_cost_ms";

    /** 幂等命中计数指标名。 */
    private static final String METRIC_IDEMPOTENT_HIT = "todo_create_idempotent_hit_total";

    private final MeterRegistry meterRegistry;

    private final Map<String, Counter> resultCounters = new ConcurrentHashMap<>();

    private final Map<String, DistributionSummary> costSummaries = new ConcurrentHashMap<>();

    private final Counter idempotentHitCounter;

    public TodoCreateMetrics(MeterRegistry meterRegistry) {
        this.meterRegistry = meterRegistry;
        this.idempotentHitCounter = Counter.builder(METRIC_IDEMPOTENT_HIT)
                .description("创建待办事项幂等命中次数")
                .register(meterRegistry);
    }

    /**
     * 上报一次创建请求的埋点。
     *
     * @param resultCode    结果码，成功为 OK，失败为错误码
     * @param costMillis    耗时（毫秒）
     * @param idempotentHit 是否为幂等命中
     */
    public void record(String resultCode, long costMillis, boolean idempotentHit) {
        try {
            resultCounter(resultCode).increment();
            costSummary(resultCode).record(costMillis);
            if (idempotentHit) {
                idempotentHitCounter.increment();
            }
            LOGGER.info("todo_create_total result={}, cost={}ms, idempotentHit={}",
                    resultCode, costMillis, idempotentHit);
        } catch (RuntimeException ex) {
            LOGGER.warn("todo create metrics failed, result={}", resultCode, ex);
        }
    }

    /**
     * 读取指定结果码的累计次数，供运维巡检与测试断言使用。
     *
     * @param key 结果码或 {@link #KEY_IDEMPOTENT_HIT}
     * @return 累计次数，未记录时返回 0
     */
    public long count(String key) {
        Counter counter = KEY_IDEMPOTENT_HIT.equals(key) ? idempotentHitCounter : resultCounters.get(key);
        return counter == null ? 0L : (long) counter.count();
    }

    private Counter resultCounter(String resultCode) {
        return resultCounters.computeIfAbsent(resultCode, code -> Counter.builder(METRIC_TOTAL)
                .description("创建待办事项请求数，按结果码区分")
                .tag(TAG_RESULT, code)
                .register(meterRegistry));
    }

    private DistributionSummary costSummary(String resultCode) {
        return costSummaries.computeIfAbsent(resultCode, code -> DistributionSummary.builder(METRIC_COST_MS)
                .description("创建待办事项耗时（毫秒）")
                .baseUnit("milliseconds")
                .publishPercentileHistogram()
                .tag(TAG_RESULT, code)
                .register(meterRegistry));
    }
}
