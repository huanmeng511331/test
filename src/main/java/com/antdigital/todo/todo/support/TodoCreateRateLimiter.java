package com.antdigital.todo.todo.support;

import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.exception.BizException;
import com.antdigital.todo.common.exception.TodoErrorEnum;
import com.antdigital.todo.todo.config.TodoCreateProperties;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Component;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.function.LongSupplier;

/**
 * 创建待办事项限流器（系分 R08）。
 *
 * <p>单用户（tenantId + creator）与集群两级固定窗口限流，超限快速失败并返回 TODO_003。</p>
 *
 * @author AiWork
 */
@Component
public class TodoCreateRateLimiter {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoCreateRateLimiter.class);

    /** 已跟踪用户数超过该阈值时触发过期清理，避免内存膨胀。 */
    private static final int MAX_TRACKED_USERS = 100_000;

    /** 过期窗口容忍时长（毫秒）。 */
    private static final long EXPIRED_WINDOW_MILLIS = 2000L;

    private final Map<String, FixedWindowCounter> userCounters = new ConcurrentHashMap<>();

    private final FixedWindowCounter clusterCounter;

    private final int userQpsLimit;

    private final LongSupplier timeSupplier;

    @Autowired
    public TodoCreateRateLimiter(TodoCreateProperties properties) {
        this(properties, System::currentTimeMillis);
    }

    TodoCreateRateLimiter(TodoCreateProperties properties, LongSupplier timeSupplier) {
        this.userQpsLimit = properties.getUserQpsLimit();
        this.clusterCounter = new FixedWindowCounter(properties.getClusterQpsLimit(), timeSupplier);
        this.timeSupplier = timeSupplier;
    }

    /**
     * 校验当前调用者是否允许创建，超限抛出 {@link TodoErrorEnum#RATE_LIMITED}。
     *
     * @param invoker 调用者上下文
     */
    public void acquire(InvokerContext invoker) {
        tryAcquireCluster();
        tryAcquireUser(buildUserKey(invoker));
    }

    private void tryAcquireCluster() {
        if (!clusterCounter.tryAcquire()) {
            LOGGER.warn("todo create rate limited, scope=cluster");
            throw new BizException(TodoErrorEnum.RATE_LIMITED);
        }
    }

    private void tryAcquireUser(String userKey) {
        if (userCounters.size() > MAX_TRACKED_USERS) {
            evictExpiredCounters();
        }
        FixedWindowCounter counter = userCounters.computeIfAbsent(userKey,
                key -> new FixedWindowCounter(userQpsLimit, timeSupplier));
        if (!counter.tryAcquire()) {
            LOGGER.warn("todo create rate limited, scope=user, userKey={}", userKey);
            throw new BizException(TodoErrorEnum.RATE_LIMITED);
        }
    }

    private void evictExpiredCounters() {
        long expiredBefore = timeSupplier.getAsLong() - EXPIRED_WINDOW_MILLIS;
        userCounters.entrySet().removeIf(entry -> entry.getValue().currentWindowStart() < expiredBefore);
    }

    private String buildUserKey(InvokerContext invoker) {
        return invoker.tenantId() + '#' + invoker.creator();
    }
}
