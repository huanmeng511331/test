package com.dtazziboot.todo.service.impl;

import com.dtazziboot.todo.dao.entity.TodoRequestLogDO;
import com.dtazziboot.todo.dao.mapper.TodoRequestLogMapper;
import com.dtazziboot.todo.service.TodoRequestLogService;
import org.springframework.dao.DuplicateKeyException;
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
    public boolean register(Long tenantId, Long ownerId, String requestId, Long itemId) {
        TodoRequestLogDO requestLog = new TodoRequestLogDO();
        requestLog.setTenantId(tenantId);
        requestLog.setOwnerId(ownerId);
        requestLog.setRequestId(requestId);
        requestLog.setItemId(itemId);
        try {
            todoRequestLogMapper.insert(requestLog);
            return true;
        } catch (DuplicateKeyException e) {
            // 并发同幂等键：唯一键兜底，交由调用方回读历史结果
            return false;
        }
    }
}
