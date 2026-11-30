package com.antdigital.todo.task.service;

import com.antdigital.todo.task.converter.TodoTaskConverter;
import com.antdigital.todo.task.dao.repository.TodoTaskRepository;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import org.springframework.stereotype.Component;

import java.util.Optional;

/**
 * 幂等前置探测：按「创建人 + 请求标识」查询已有记录。
 *
 * <p>探测仅用于减少无效写入，正确性由数据库唯一索引
 * {@code uk_biz_todo_task_req} 保证。</p>
 */
@Component
public class TodoTaskIdempotentGuard {

    private final TodoTaskRepository todoTaskRepository;

    private final TodoTaskConverter todoTaskConverter;

    public TodoTaskIdempotentGuard(TodoTaskRepository todoTaskRepository, TodoTaskConverter todoTaskConverter) {
        this.todoTaskRepository = todoTaskRepository;
        this.todoTaskConverter = todoTaskConverter;
    }

    /**
     * 查询幂等命中的已有记录。
     *
     * @param tenantId  租户 ID
     * @param creatorId 创建人 ID
     * @param requestId 请求幂等标识
     * @return 命中时返回已有记录，否则返回空
     */
    public Optional<TodoTaskVO> findReplay(String tenantId, String creatorId, String requestId) {
        TodoTaskDO existing = todoTaskRepository.selectByRequestId(tenantId, creatorId, requestId);
        return existing == null ? Optional.empty() : Optional.of(todoTaskConverter.toVO(existing));
    }
}
