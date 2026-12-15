package com.example.todo.common;

import java.time.Duration;

import io.micrometer.core.instrument.MeterRegistry;
import org.springframework.stereotype.Component;

/**
 * 待办事项业务埋点：调用量、结果分布与耗时。
 */
@Component
public class TodoMetrics {

    private static final String REQUEST_METRIC = "todo.item.create.requests";
    private static final String LATENCY_METRIC = "todo.item.create.latency";
    private static final String RESULT_TAG = "result";

    private final MeterRegistry meterRegistry;

    public TodoMetrics(MeterRegistry meterRegistry) {
        this.meterRegistry = meterRegistry;
    }

    /**
     * 记录一次创建请求的结果与耗时。
     *
     * @param resultCode 结果码（OK 或错误码）
     * @param durationNanos 请求耗时（纳秒）
     */
    public void recordCreate(String resultCode, long durationNanos) {
        meterRegistry.counter(REQUEST_METRIC, RESULT_TAG, resultCode).increment();
        meterRegistry.timer(LATENCY_METRIC, RESULT_TAG, resultCode).record(Duration.ofNanos(durationNanos));
    }
}
