package com.antdigital.todo.task.service;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.task.converter.TodoTaskConverter;
import com.antdigital.todo.task.dao.repository.TodoTaskRepository;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;

import java.util.Objects;
import java.util.Optional;

/**
 * 幂等前置探测：按「创建人 + 请求标识」查询已有记录。
 *
 * <p>探测仅用于减少无效写入，正确性由数据库唯一索引
 * {@code uk_biz_todo_task_req(creator_id, request_id)} 保证。</p>
 *
 * <p>查询列必须与唯一索引列严格一致（不含 {@code tenant_id}）：否则同一
 * {@code creator_id + request_id} 出现在不同租户时，唯一键冲突后的重查会因租户过滤
 * 查不到记录，把幂等命中错报成 {@code TODO_006}（G2.3）。命中记录的租户与当前登录租户
 * 不一致时直接拒绝复用，避免跨租户读取。</p>
 */
@Component
public class TodoTaskIdempotentGuard {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoTaskIdempotentGuard.class);

    private final TodoTaskRepository todoTaskRepository;

    private final TodoTaskConverter todoTaskConverter;

    public TodoTaskIdempotentGuard(TodoTaskRepository todoTaskRepository, TodoTaskConverter todoTaskConverter) {
        this.todoTaskRepository = todoTaskRepository;
        this.todoTaskConverter = todoTaskConverter;
    }

    /**
     * 查询幂等命中的已有记录。
     *
     * @param tenantId  当前登录租户 ID，用于归属校验
     * @param creatorId 创建人 ID
     * @param requestId 请求幂等标识
     * @return 命中且归属一致时返回已有记录，否则返回空
     * @throws BusinessException 命中记录归属其他租户时抛出 {@code TODO_006}
     */
    public Optional<TodoTaskVO> findReplay(String tenantId, String creatorId, String requestId) {
        TodoTaskDO existing = todoTaskRepository.selectByRequestId(creatorId, requestId);
        if (existing == null) {
            return Optional.empty();
        }
        if (!Objects.equals(existing.getTenantId(), tenantId)) {
            LOGGER.warn("幂等键跨租户冲突，拒绝复用, tenantId={}, existedTenantId={},"
                            + " creatorId={}, requestId={}",
                    tenantId, existing.getTenantId(), creatorId, requestId);
            throw new BusinessException(ResultCodeEnum.TODO_006);
        }
        return Optional.of(todoTaskConverter.toVO(existing));
    }
}
