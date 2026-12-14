package com.dtazziboot.todo.service.impl;

import com.dtazziboot.todo.dao.entity.TodoRequestLogDO;
import com.dtazziboot.todo.dao.mapper.TodoRequestLogMapper;
import com.dtazziboot.todo.service.TodoRequestLogService;
import org.springframework.stereotype.Service;

/**
 * 幂等键支撑服务实现
 *
 * @author AiWork
 * @date 2026/12/14
 */
@Service
public class TodoRequestLogServiceImpl implements TodoRequestLogService {

    private final TodoRequestLogMapper todoRequestLogMapper;

    /**
     * 构造幂等支撑服务
     *
     * @param todoRequestLogMapper 幂等记录数据访问接口
     */
    public TodoRequestLogServiceImpl(TodoRequestLogMapper todoRequestLogMapper) {
        this.todoRequestLogMapper = todoRequestLogMapper;
    }

    @Override
    public TodoRequestLogDO queryByRequestId(Long tenantId, Long ownerId, String requestId) {
        return todoRequestLogMapper.selectByRequestId(tenantId, ownerId, requestId);
    }

    @Override
    public void register(Long tenantId, Long ownerId, String requestId, Long itemId) {
        TodoRequestLogDO requestLog = new TodoRequestLogDO();
        requestLog.setTenantId(tenantId);
        requestLog.setOwnerId(ownerId);
        requestLog.setRequestId(requestId);
        requestLog.setItemId(itemId);
        // 唯一键冲突不在此捕获：一旦捕获，当前事务已 rollback-only，
        // 调用方无法在同一事务内回读
        todoRequestLogMapper.insert(requestLog);
    }
}
