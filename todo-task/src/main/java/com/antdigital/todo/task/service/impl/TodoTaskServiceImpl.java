package com.antdigital.todo.task.service.impl;

import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.id.RequestIdResolver;
import com.antdigital.todo.task.converter.TodoTaskConverter;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TaskCreateGate;
import com.antdigital.todo.task.service.TodoTaskIdempotentGuard;
import com.antdigital.todo.task.service.TodoTaskRateLimiter;
import com.antdigital.todo.task.service.TodoTaskService;
import com.antdigital.todo.task.service.TodoTaskValidator;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;

import java.util.Optional;

/**
 * 待办事项服务实现。
 *
 * <p>负责事务外的准入与编排：开关/灰度判定、限流、幂等键解析、入参校验与幂等探测；
 * 落库事务由 {@link TodoTaskPersister} 承载，事务内只写主记录与操作日志。</p>
 */
@Service
public class TodoTaskServiceImpl implements TodoTaskService {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoTaskServiceImpl.class);

    private final TaskCreateGate taskCreateGate;

    private final TodoTaskRateLimiter todoTaskRateLimiter;

    private final TodoTaskValidator todoTaskValidator;

    private final TodoTaskIdempotentGuard todoTaskIdempotentGuard;

    private final TodoTaskPersister todoTaskPersister;

    private final RequestIdResolver requestIdResolver;

    private final TodoTaskConverter todoTaskConverter;

    public TodoTaskServiceImpl(TaskCreateGate taskCreateGate,
                               TodoTaskRateLimiter todoTaskRateLimiter,
                               TodoTaskValidator todoTaskValidator,
                               TodoTaskIdempotentGuard todoTaskIdempotentGuard,
                               TodoTaskPersister todoTaskPersister,
                               RequestIdResolver requestIdResolver,
                               TodoTaskConverter todoTaskConverter) {
        this.taskCreateGate = taskCreateGate;
        this.todoTaskRateLimiter = todoTaskRateLimiter;
        this.todoTaskValidator = todoTaskValidator;
        this.todoTaskIdempotentGuard = todoTaskIdempotentGuard;
        this.todoTaskPersister = todoTaskPersister;
        this.requestIdResolver = requestIdResolver;
        this.todoTaskConverter = todoTaskConverter;
    }

    @Override
    public TodoTaskVO createTask(TodoTaskCreateCmd cmd, OperatorContext operator) {
        taskCreateGate.check(operator);
        todoTaskRateLimiter.acquire(operator);
        String requestId = requestIdResolver.resolve(cmd.getRequestId());
        cmd.setRequestId(requestId);
        todoTaskValidator.validate(cmd);
        Optional<TodoTaskVO> replay = todoTaskIdempotentGuard.findReplay(operator.tenantId(), operator.userId(),
                requestId);
        if (replay.isPresent()) {
            LOGGER.info("命中幂等，返回已有记录, tenantId={}, creatorId={}, requestId={}",
                    operator.tenantId(), operator.userId(), requestId);
            return replay.get();
        }
        TodoTaskDO todoTaskDO = todoTaskConverter.toDO(cmd, operator, requestId);
        TodoTaskVO created = todoTaskPersister.persist(todoTaskDO, operator, requestId);
        LOGGER.info("创建待办成功, id={}, creatorId={}, requestId={}", created.getId(), operator.userId(), requestId);
        return created;
    }
}
