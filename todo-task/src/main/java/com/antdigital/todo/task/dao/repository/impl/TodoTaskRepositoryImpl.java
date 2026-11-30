package com.antdigital.todo.task.dao.repository.impl;

import com.antdigital.todo.task.dao.mapper.TodoTaskMapper;
import com.antdigital.todo.task.dao.repository.TodoTaskRepository;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.stereotype.Repository;

/**
 * 待办事项仓储实现。
 */
@Repository
public class TodoTaskRepositoryImpl implements TodoTaskRepository {

    private static final int EXPECTED_AFFECTED_ROWS = 1;

    private final TodoTaskMapper todoTaskMapper;

    public TodoTaskRepositoryImpl(TodoTaskMapper todoTaskMapper) {
        this.todoTaskMapper = todoTaskMapper;
    }

    @Override
    public Long insert(TodoTaskDO todoTaskDO) {
        int affectedRows = todoTaskMapper.insert(todoTaskDO);
        if (affectedRows != EXPECTED_AFFECTED_ROWS || todoTaskDO.getId() == null) {
            throw new DataIntegrityViolationException("待办记录写入失败, affectedRows=" + affectedRows);
        }
        return todoTaskDO.getId();
    }

    @Override
    public TodoTaskDO selectByRequestId(String tenantId, String creatorId, String requestId) {
        return todoTaskMapper.selectByRequestId(tenantId, creatorId, requestId);
    }
}
