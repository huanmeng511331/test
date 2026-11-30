package com.antdigital.todo.todo.support;

import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.exception.BizException;
import com.antdigital.todo.common.exception.TodoErrorEnum;
import com.antdigital.todo.todo.config.TodoCreateProperties;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.function.LongSupplier;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Component;

/**
 * 创建待办事项限流器（系分 R08）。
 *
 * <p>两级固定窗口限流：先校验单用户（tenantId + creator）额度，再扣减进程内集群额度，
 * 避免被单用户拒绝的请求消耗集群配额。集群额度为「单实例」口径，多副本部署时
 * {@code todo.create.cluster-qps-limit} 需按「200 / 副本数」配置，集群级精确限流由网关承担。</p>
 * <p>超限快速失败并返回 TODO_003。</p>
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
        if (this.userQpsLimit <= 0 || properties.getClusterQpsLimit() <= 0) {
            LOGGER.warn("todo create rate limit disabled by non-positive config, userQpsLimit={}, "
                    + "clusterQpsLimit={}", this.userQpsLimit, properties.getClusterQpsLimit());
        }
    }

    /**
     * 校验当前调用者是否允许创建，超限抛出 {@link TodoErrorEnum#RATE_LIMITED}。
     *
     * @param invoker 调用者上下文
     */
    public void acquire(InvokerContext invoker) {
        tryAcquireUser(buildUserKey(invoker));
        tryAcquireCluster();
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
