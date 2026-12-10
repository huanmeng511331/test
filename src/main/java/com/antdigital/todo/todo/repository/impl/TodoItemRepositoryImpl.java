package com.antdigital.todo.todo.repository.impl;

import com.antdigital.todo.todo.dao.mapper.TodoItemMapper;
import com.antdigital.todo.todo.model.entity.TodoItemDO;
import com.antdigital.todo.todo.repository.TodoItemRepository;
import org.springframework.stereotype.Repository;

/**
 * 待办事项数据访问实现：委托 MyBatis Mapper，不做业务判断。
 *
 * @author AiWork
 */
@Repository
public class TodoItemRepositoryImpl implements TodoItemRepository {

    private final TodoItemMapper todoItemMapper;

    public TodoItemRepositoryImpl(TodoItemMapper todoItemMapper) {
        this.todoItemMapper = todoItemMapper;
    }

    @Override
    public TodoItemDO queryByRequestId(String tenantId, String requestId) {
        return todoItemMapper.selectByRequestId(tenantId, requestId);
    }

    @Override
    public int insert(TodoItemDO record) {
        return todoItemMapper.insert(record);
    }
}
