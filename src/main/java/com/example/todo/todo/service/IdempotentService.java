package com.example.todo.todo.service;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Propagation;
import org.springframework.transaction.annotation.Transactional;

import com.example.todo.todo.dao.mapper.TodoItemMapper;
import com.example.todo.todo.model.entity.TodoItemDO;

/**
 * 幂等组件：基于唯一索引 (tenant_id, owner_id, idem_key) 提供幂等键查询能力。
 */
@Service
public class IdempotentService {

    private final TodoItemMapper todoItemMapper;

    public IdempotentService(TodoItemMapper todoItemMapper) {
        this.todoItemMapper = todoItemMapper;
    }

    /**
     * 查询幂等键已存在的待办记录，不存在返回 null。
     *
     * <p>使用独立事务（REQUIRES_NEW）读取最新已提交数据，避免在外层事务的
     * MySQL RR 快照下回查不到并发事务已提交的记录。
     */
    @Transactional(propagation = Propagation.REQUIRES_NEW, readOnly = true)
    public TodoItemDO findExisting(Long tenantId, Long ownerId, String idemKey) {
        return todoItemMapper.selectByIdemKey(tenantId, ownerId, idemKey);
    }
}
