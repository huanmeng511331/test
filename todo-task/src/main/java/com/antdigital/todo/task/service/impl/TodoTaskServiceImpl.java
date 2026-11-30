package com.antdigital.todo.task.service.impl;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.common.id.RequestIdResolver;
import com.antdigital.todo.common.metrics.MetricNames;
import com.antdigital.todo.task.converter.TodoTaskConverter;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TaskCreateGate;
import com.antdigital.todo.task.service.TodoTaskIdempotentGuard;
import com.antdigital.todo.task.service.TodoTaskRateLimiter;
import com.antdigital.todo.task.service.TodoTaskService;
import com.antdigital.todo.task.service.TodoTaskValidator;
import io.micrometer.core.instrument.MeterRegistry;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;

import java.util.Optional;
import java.util.concurrent.TimeUnit;

/**
 * 待办事项服务实现。
 *
 * <p>负责事务外的准入与编排：开关/灰度判定、限流、幂等键解析、
 * 入参校验与幂等探测；落库事务由 {@link TodoTaskPersister} 承载，
 * 事务内只写主记录与操作日志。</p>
 *
 * <p>出口统一上报 {@code todo.task.create.result} 与 {@code todo.task.create.rt}
 * （维度均为 {@code code}）；幂等命中与限流分别在对应分支计数（设计 §7.1）。
 * 日志中的 {@code traceId} 由登录态过滤器写入 MDC 后自动输出。</p>
 */
@Service
public class TodoTaskServiceImpl implements TodoTaskService {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoTaskServiceImpl.class);

    private static final long NANOS_PER_MILLI = 1_000_000L;

    private final TaskCreateGate taskCreateGate;

    private final TodoTaskRateLimiter todoTaskRateLimiter;

    private final TodoTaskValidator todoTaskValidator;

    private final TodoTaskIdempotentGuard todoTaskIdempotentGuard;

    private final TodoTaskPersister todoTaskPersister;

    private final RequestIdResolver requestIdResolver;

    private final TodoTaskConverter todoTaskConverter;

    private final MeterRegistry meterRegistry;

    public TodoTaskServiceImpl(TaskCreateGate taskCreateGate,
                               TodoTaskRateLimiter todoTaskRateLimiter,
                               TodoTaskValidator todoTaskValidator,
                               TodoTaskIdempotentGuard todoTaskIdempotentGuard,
                               TodoTaskPersister todoTaskPersister,
                               RequestIdResolver requestIdResolver,
                               TodoTaskConverter todoTaskConverter,
                               MeterRegistry meterRegistry) {
        this.taskCreateGate = taskCreateGate;
        this.todoTaskRateLimiter = todoTaskRateLimiter;
        this.todoTaskValidator = todoTaskValidator;
        this.todoTaskIdempotentGuard = todoTaskIdempotentGuard;
        this.todoTaskPersister = todoTaskPersister;
        this.requestIdResolver = requestIdResolver;
        this.todoTaskConverter = todoTaskConverter;
        this.meterRegistry = meterRegistry;
    }

    @Override
    public TodoTaskVO createTask(TodoTaskCreateCmd cmd, OperatorContext operator) {
        long startNanos = System.nanoTime();
        String resultCode = ResultCodeEnum.OK.getCode();
        try {
            taskCreateGate.check(operator);
            todoTaskRateLimiter.acquire(operator);
            String requestId = requestIdResolver.resolve(cmd.getRequestId());
            cmd.setRequestId(requestId);
            todoTaskValidator.validate(cmd);
            Optional<TodoTaskVO> replay = todoTaskIdempotentGuard.findReplay(operator.tenantId(),
                    operator.userId(), requestId);
            if (replay.isPresent()) {
                meterRegistry.counter(MetricNames.TODO_TASK_CREATE_IDEMPOTENT_HIT,
                        MetricNames.TAG_TENANT_ID, operator.tenantId()).increment();
                LOGGER.info("命中幂等，返回已有记录, tenantId={}, creatorId={}, requestId={}",
                        operator.tenantId(), operator.userId(), requestId);
                return replay.get();
            }
            TodoTaskDO todoTaskDO = todoTaskConverter.toDO(cmd, operator, requestId);
            TodoTaskVO created = todoTaskPersister.persist(todoTaskDO, operator, requestId);
            LOGGER.info("创建待办成功, id={}, creatorId={}, requestId={}, rt={}ms", created.getId(),
                    operator.userId(), requestId, elapsedMillis(startNanos));
            return created;
        } catch (BusinessException exception) {
            resultCode = exception.getResultCode().getCode();
            recordRateLimited(exception, operator);
            throw exception;
        } catch (RuntimeException exception) {
            resultCode = ResultCodeEnum.TODO_006.getCode();
            LOGGER.error("创建待办未知异常, tenantId={}, creatorId={}", operator.tenantId(), operator.userId(),
                    exception);
            throw exception;
        } finally {
            recordCreateResult(resultCode, System.nanoTime() - startNanos);
        }
    }

    private void recordRateLimited(BusinessException exception, OperatorContext operator) {
        if (exception.getResultCode() != ResultCodeEnum.TODO_008) {
            return;
        }
        meterRegistry.counter(MetricNames.TODO_TASK_CREATE_RATE_LIMITED,
                MetricNames.TAG_TENANT_ID, operator.tenantId()).increment();
    }

    private void recordCreateResult(String resultCode, long elapsedNanos) {
        meterRegistry.counter(MetricNames.TODO_TASK_CREATE_RESULT,
                MetricNames.TAG_CODE, resultCode).increment();
        meterRegistry.timer(MetricNames.TODO_TASK_CREATE_RT,
                MetricNames.TAG_CODE, resultCode).record(elapsedNanos, TimeUnit.NANOSECONDS);
    }

    private long elapsedMillis(long startNanos) {
        return (System.nanoTime() - startNanos) / NANOS_PER_MILLI;
    }
}
