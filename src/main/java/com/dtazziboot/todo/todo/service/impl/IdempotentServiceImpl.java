package com.dtazziboot.todo.todo.service.impl;

import java.time.LocalDateTime;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.UserContext;
import com.dtazziboot.todo.support.util.DateTimeSupport;
import com.dtazziboot.todo.todo.common.TodoProcStatusEnum;
import com.dtazziboot.todo.todo.dao.entity.TodoRequestLogDO;
import com.dtazziboot.todo.todo.dao.mapper.TodoRequestLogMapper;
import com.dtazziboot.todo.todo.service.IdempotentService;
import org.springframework.dao.DuplicateKeyException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Propagation;
import org.springframework.transaction.annotation.Transactional;

/**
 * 幂等控制实现：以 todo_request_log 唯一索引为权威依据，Redis 仅作可选加速
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Service
public class IdempotentServiceImpl implements IdempotentService {

    /**
     * 未生成业务主键的占位值
     */
    private static final long NO_ITEM_ID = 0L;

    private final TodoRequestLogMapper todoRequestLogMapper;

    public IdempotentServiceImpl(TodoRequestLogMapper todoRequestLogMapper) {
        this.todoRequestLogMapper = todoRequestLogMapper;
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public Long acquire(UserContext userContext, String bizType, String requestId) {
        TodoRequestLogDO existing = todoRequestLogMapper.selectByKey(
                userContext.getTenantId(), userContext.getUserId(), bizType, requestId);
        if (existing != null) {
            return resolveExisting(existing);
        }
        TodoRequestLogDO processing = buildProcessingLog(userContext, bizType, requestId);
        try {
            todoRequestLogMapper.insert(processing);
            return null;
        } catch (DuplicateKeyException e) {
            // 并发请求先插入成功，回查后按其状态返回
            TodoRequestLogDO concurrent = todoRequestLogMapper.selectByKey(
                    userContext.getTenantId(), userContext.getUserId(), bizType, requestId);
            if (concurrent == null) {
                throw new BusinessException(ErrorCode.TODO_DUPLICATED_PROCESSING, e);
            }
            return resolveExisting(concurrent);
        }
    }

    @Override
    public void confirm(UserContext userContext, String bizType, String requestId, long itemId) {
        todoRequestLogMapper.markSuccess(userContext.getTenantId(), userContext.getUserId(),
                bizType, requestId, itemId);
    }

    @Override
    @Transactional(propagation = Propagation.REQUIRES_NEW, rollbackFor = Exception.class)
    public void release(UserContext userContext, String bizType, String requestId, String failCode) {
        todoRequestLogMapper.markFailed(userContext.getTenantId(), userContext.getUserId(),
                bizType, requestId, failCode);
    }

    /**
     * 依据已有记录状态决定返回值：成功回放业务主键，处理中拒绝，失败允许重试
     *
     * @param existing 已有的幂等记录
     * @return 已成功的业务主键或 null
     */
    private Long resolveExisting(TodoRequestLogDO existing) {
        Integer procStatus = existing.getProcStatus();
        if (procStatus != null && procStatus == TodoProcStatusEnum.SUCCESS.getCode()) {
            return existing.getItemId();
        }
        if (procStatus != null && procStatus == TodoProcStatusEnum.PROCESSING.getCode()) {
            throw new BusinessException(ErrorCode.TODO_DUPLICATED_PROCESSING);
        }
        // 上次处理失败：允许同幂等键重试
        todoRequestLogMapper.markFailed(existing.getTenantId(), existing.getUserId(),
                existing.getBizType(), existing.getRequestId(), "");
        return null;
    }

    /**
     * 构造处理中的幂等记录
     *
     * @param userContext 当前用户
     * @param bizType     幂等业务类型
     * @param requestId   幂等键
     * @return 幂等记录
     */
    private TodoRequestLogDO buildProcessingLog(UserContext userContext, String bizType, String requestId) {
        LocalDateTime now = DateTimeSupport.nowInBusinessZone();
        TodoRequestLogDO record = new TodoRequestLogDO();
        record.setTenantId(userContext.getTenantId());
        record.setUserId(userContext.getUserId());
        record.setBizType(bizType);
        record.setRequestId(requestId);
        record.setItemId(NO_ITEM_ID);
        record.setProcStatus(TodoProcStatusEnum.PROCESSING.getCode());
        record.setFailCode("");
        record.setGmtCreate(now);
        record.setGmtModified(now);
        return record;
    }
}
