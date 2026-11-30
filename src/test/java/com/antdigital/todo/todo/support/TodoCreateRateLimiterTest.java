package com.antdigital.todo.todo.support;

import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.exception.BizException;
import com.antdigital.todo.todo.config.TodoCreateProperties;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import java.util.concurrent.atomic.AtomicLong;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatCode;
import static org.assertj.core.api.Assertions.catchThrowableOfType;

/**
 * {@link TodoCreateRateLimiter} 单元测试：覆盖 R08 单用户与集群限流。
 *
 * @author AiWork
 */
class TodoCreateRateLimiterTest {

    private static final String TENANT_ID = "TENANT0001";

    private static final String CREATOR = "021337";

    private static final long WINDOW_START_MILLIS = 1_700_000_000_000L;

    private TodoCreateProperties properties;

    private AtomicLong now;

    @BeforeEach
    void setUp() {
        properties = new TodoCreateProperties();
        properties.setUserQpsLimit(2);
        properties.setClusterQpsLimit(10);
        now = new AtomicLong(WINDOW_START_MILLIS);
    }

    @Test
    void should_rejectCreate_when_userExceedsQpsLimit() {
        // Arrange
        TodoCreateRateLimiter rateLimiter = new TodoCreateRateLimiter(properties, now::get);
        InvokerContext invoker = new InvokerContext(TENANT_ID, CREATOR);
        rateLimiter.acquire(invoker);
        rateLimiter.acquire(invoker);

        // Act
        BizException exception = catchThrowableOfType(() -> rateLimiter.acquire(invoker), BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo("TODO_003");
    }

    @Test
    void should_allowCreate_when_windowRolledOver() {
        // Arrange
        TodoCreateRateLimiter rateLimiter = new TodoCreateRateLimiter(properties, now::get);
        InvokerContext invoker = new InvokerContext(TENANT_ID, CREATOR);
        rateLimiter.acquire(invoker);
        rateLimiter.acquire(invoker);
        now.addAndGet(1000L);

        // Act & Assert
        assertThatCode(() -> rateLimiter.acquire(invoker)).doesNotThrowAnyException();
    }

    @Test
    void should_rejectCreate_when_clusterLimitReached() {
        // Arrange
        properties.setClusterQpsLimit(1);
        TodoCreateRateLimiter rateLimiter = new TodoCreateRateLimiter(properties, now::get);
        rateLimiter.acquire(new InvokerContext(TENANT_ID, CREATOR));

        // Act
        BizException exception = catchThrowableOfType(
                () -> rateLimiter.acquire(new InvokerContext(TENANT_ID, "021338")), BizException.class);

        // Assert
        assertThat(exception).isNotNull();
        assertThat(exception.getErrorCode()).isEqualTo("TODO_003");
    }

    @Test
    void should_allowCreate_when_limitNotPositive() {
        // Arrange
        properties.setUserQpsLimit(0);
        properties.setClusterQpsLimit(0);
        TodoCreateRateLimiter rateLimiter = new TodoCreateRateLimiter(properties, now::get);
        InvokerContext invoker = new InvokerContext(TENANT_ID, CREATOR);

        // Act & Assert
        assertThatCode(() -> {
            rateLimiter.acquire(invoker);
            rateLimiter.acquire(invoker);
            rateLimiter.acquire(invoker);
        }).doesNotThrowAnyException();
    }
}
