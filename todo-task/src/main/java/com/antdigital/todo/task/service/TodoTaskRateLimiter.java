package com.antdigital.todo.task.service;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.common.ratelimit.RateLimitClient;
import com.antdigital.todo.task.config.TodoTaskCreateProperties;
import com.antdigital.todo.task.constant.TodoTaskConstants;
import org.springframework.stereotype.Component;

/**
 * 创建待办限流控制：按「租户 + 用户」维度计数。
 *
 * <p>Redis 不可用时由 {@link RateLimitClient} 实现降级为本地计数，功能不受阻断。</p>
 */
@Component
public class TodoTaskRateLimiter {

    private final RateLimitClient rateLimitClient;

    private final TodoTaskCreateProperties properties;

    public TodoTaskRateLimiter(RateLimitClient rateLimitClient, TodoTaskCreateProperties properties) {
        this.rateLimitClient = rateLimitClient;
        this.properties = properties;
    }

    /**
     * 尝试获取一次创建配额。
     *
     * @param operator 操作人上下文
     * @throws BusinessException 超出阈值时抛出 {@code TODO_008}
     */
    public void acquire(OperatorContext operator) {
        String key = TodoTaskConstants.RATE_LIMIT_KEY_PREFIX + ":" + operator.tenantId() + ":" + operator.userId();
        boolean acquired = rateLimitClient.tryAcquire(key, properties.getRateLimit(),
                properties.getRateLimitWindowSeconds());
        if (!acquired) {
            throw new BusinessException(ResultCodeEnum.TODO_008, properties.getRateLimitWindowSeconds());
        }
    }
}
