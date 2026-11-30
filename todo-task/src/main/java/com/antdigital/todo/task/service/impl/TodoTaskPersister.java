package com.antdigital.todo.task.service.impl;

import com.antdigital.todo.audit.service.OperateLogService;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.task.converter.TodoTaskConverter;
import com.antdigital.todo.task.dao.repository.TodoTaskRepository;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TodoTaskIdempotentGuard;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataAccessException;
import org.springframework.dao.DuplicateKeyException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/**
 * 待办事项落库执行器。
 *
 * <p>事务边界唯一落点：事务内只包含「插入待办记录 + 插入操作日志」两次写入；
 * 开关判定、限流、入参校验与幂等探测均在事务外完成，
 * 避免长事务与无效占用连接。</p>
 */
@Service
public class TodoTaskPersister {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoTaskPersister.class);

    private static final int TRANSACTION_TIMEOUT_SECONDS = 3;

    private final TodoTaskRepository todoTaskRepository;

    private final TodoTaskIdempotentGuard todoTaskIdempotentGuard;

    private final OperateLogService operateLogService;

    private final TodoTaskConverter todoTaskConverter;

    public TodoTaskPersister(TodoTaskRepository todoTaskRepository,
                             TodoTaskIdempotentGuard todoTaskIdempotentGuard,
                             OperateLogService operateLogService,
                             TodoTaskConverter todoTaskConverter) {
        this.todoTaskRepository = todoTaskRepository;
        this.todoTaskIdempotentGuard = todoTaskIdempotentGuard;
        this.operateLogService = operateLogService;
        this.todoTaskConverter = todoTaskConverter;
    }

    /**
     * 在同一事务内写入待办主记录与创建操作日志。
     *
     * @param todoTaskDO 待办数据对象
     * @param operator   操作人上下文
     * @param requestId  幂等标识
     * @return 创建结果
     */
    @Transactional(rollbackFor = Exception.class, timeout = TRANSACTION_TIMEOUT_SECONDS)
    public TodoTaskVO persist(TodoTaskDO todoTaskDO, OperatorContext operator, String requestId) {
        Long taskId;
        try {
            taskId = todoTaskRepository.insert(todoTaskDO);
        } catch (DuplicateKeyException exception) {
            LOGGER.warn("唯一键冲突，按幂等键重查, tenantId={}, creatorId={}, requestId={}",
                    operator.tenantId(), operator.userId(), requestId);
            return todoTaskIdempotentGuard.findReplay(operator.tenantId(), operator.userId(), requestId)
                    .orElseThrow(() -> new BusinessException(ResultCodeEnum.TODO_006, exception));
        } catch (DataAccessException exception) {
            LOGGER.error("待办记录写入失败, creatorId={}, requestId={}",
                    operator.userId(), requestId, exception);
            throw new BusinessException(ResultCodeEnum.TODO_006, exception);
        }
        todoTaskDO.setId(taskId);
        recordAudit(todoTaskDO, operator, requestId);
        return todoTaskConverter.toVO(todoTaskDO);
    }

    /**
     * 同事务写入创建审计。
     *
     * <p>任何运行时异常都必须转换为 {@code TODO_007}：审计失败意味着业务已回滚，
     * 若按异常原始类型透出，会被兜底处理器映射为 {@code TODO_006}，
     * 甚至把系统故障伪装成参数错误（{@code IllegalArgumentException} → {@code TODO_001}），
     * 违背 R09 的接口契约。</p>
     *
     * @param todoTaskDO 已落库的待办数据对象
     * @param operator   操作人上下文
     * @param requestId  幂等标识
     */
    private void recordAudit(TodoTaskDO todoTaskDO, OperatorContext operator, String requestId) {
        try {
            operateLogService.record(todoTaskConverter.toAuditCmd(todoTaskDO, operator, requestId));
        } catch (RuntimeException exception) {
            LOGGER.error("审计留痕失败，事务回滚, id={}, creatorId={}",
                    todoTaskDO.getId(), operator.userId(), exception);
            throw new BusinessException(ResultCodeEnum.TODO_007, exception);
        }
    }
}
