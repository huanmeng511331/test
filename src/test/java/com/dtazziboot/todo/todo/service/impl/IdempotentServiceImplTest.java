package com.dtazziboot.todo.todo.service.impl;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.UserContext;
import com.dtazziboot.todo.todo.common.TodoConstants;
import com.dtazziboot.todo.todo.common.TodoProcStatusEnum;
import com.dtazziboot.todo.todo.dao.entity.TodoRequestLogDO;
import com.dtazziboot.todo.todo.dao.mapper.TodoRequestLogMapper;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.dao.DuplicateKeyException;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyLong;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * IdempotentServiceImpl 单元测试
 *
 * @author AiWork
 * @date 2026/12/01
 */
@ExtendWith(MockitoExtension.class)
class IdempotentServiceImplTest {

    private static final long TEST_TENANT_ID = 0L;
    private static final String TEST_USER_ID = "user_001";
    private static final String TEST_REQUEST_ID = "req-0001";
    private static final long TEST_ITEM_ID = 1839204756123456789L;

    @Mock
    private TodoRequestLogMapper todoRequestLogMapper;

    @InjectMocks
    private IdempotentServiceImpl idempotentService;

    // ==================== acquire 测试 ====================

    @Test
    void should_insertProcessingLog_when_firstRequest() {
        // Arrange
        when(todoRequestLogMapper.selectByKey(anyLong(), anyString(), anyString(), anyString())).thenReturn(null);
        when(todoRequestLogMapper.insert(any(TodoRequestLogDO.class))).thenReturn(1);
        ArgumentCaptor<TodoRequestLogDO> captor = ArgumentCaptor.forClass(TodoRequestLogDO.class);

        // Act
        Long result = idempotentService.acquire(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE,
                TEST_REQUEST_ID);

        // Assert
        assertThat(result).isNull();
        verify(todoRequestLogMapper).insert(captor.capture());
        TodoRequestLogDO saved = captor.getValue();
        assertThat(saved.getProcStatus()).isEqualTo(TodoProcStatusEnum.PROCESSING.getCode());
        assertThat(saved.getBizType()).isEqualTo(TodoConstants.BIZ_TYPE_TODO_CREATE);
        assertThat(saved.getItemId()).isZero();
        assertThat(saved.getGmtCreate()).isNotNull();
    }

    @Test
    void should_returnItemId_when_previousRequestSucceeded() {
        // Arrange
        when(todoRequestLogMapper.selectByKey(anyLong(), anyString(), anyString(), anyString()))
                .thenReturn(buildLog(TodoProcStatusEnum.SUCCESS, TEST_ITEM_ID));

        // Act
        Long result = idempotentService.acquire(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE,
                TEST_REQUEST_ID);

        // Assert
        assertThat(result).isEqualTo(TEST_ITEM_ID);
        verify(todoRequestLogMapper, never()).insert(any(TodoRequestLogDO.class));
    }

    @Test
    void should_throwException_when_previousRequestProcessing() {
        // Arrange
        when(todoRequestLogMapper.selectByKey(anyLong(), anyString(), anyString(), anyString()))
                .thenReturn(buildLog(TodoProcStatusEnum.PROCESSING, 0L));

        // Act & Assert
        assertThatThrownBy(() ->
                idempotentService.acquire(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE, TEST_REQUEST_ID))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_DUPLICATED_PROCESSING.getCode());
    }

    @Test
    void should_allowRetry_when_previousRequestFailed() {
        // Arrange
        when(todoRequestLogMapper.selectByKey(anyLong(), anyString(), anyString(), anyString()))
                .thenReturn(buildLog(TodoProcStatusEnum.FAILED, 0L));

        // Act
        Long result = idempotentService.acquire(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE,
                TEST_REQUEST_ID);

        // Assert
        assertThat(result).isNull();
        verify(todoRequestLogMapper).markFailed(eq(TEST_TENANT_ID), eq(TEST_USER_ID),
                eq(TodoConstants.BIZ_TYPE_TODO_CREATE), eq(TEST_REQUEST_ID), eq(""));
    }

    @Test
    void should_returnItemId_when_concurrentInsertSucceeded() {
        // Arrange
        TodoRequestLogDO succeeded = buildLog(TodoProcStatusEnum.SUCCESS, TEST_ITEM_ID);
        when(todoRequestLogMapper.selectByKey(anyLong(), anyString(), anyString(), anyString()))
                .thenReturn(null, succeeded);
        when(todoRequestLogMapper.insert(any(TodoRequestLogDO.class)))
                .thenThrow(new DuplicateKeyException("uk_todo_request_log_key"));

        // Act
        Long result = idempotentService.acquire(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE,
                TEST_REQUEST_ID);

        // Assert
        assertThat(result).isEqualTo(TEST_ITEM_ID);
    }

    @Test
    void should_throwProcessingException_when_concurrentInsertAndRecordMissing() {
        // Arrange
        when(todoRequestLogMapper.selectByKey(anyLong(), anyString(), anyString(), anyString())).thenReturn(null);
        when(todoRequestLogMapper.insert(any(TodoRequestLogDO.class)))
                .thenThrow(new DuplicateKeyException("uk_todo_request_log_key"));

        // Act & Assert
        assertThatThrownBy(() ->
                idempotentService.acquire(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE, TEST_REQUEST_ID))
                .isInstanceOf(BusinessException.class)
                .hasFieldOrPropertyWithValue("code", ErrorCode.TODO_DUPLICATED_PROCESSING.getCode());
    }

    // ==================== confirm / release 测试 ====================

    @Test
    void should_markSuccess_when_confirm() {
        // Act
        idempotentService.confirm(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE,
                TEST_REQUEST_ID, TEST_ITEM_ID);

        // Assert
        verify(todoRequestLogMapper).markSuccess(TEST_TENANT_ID, TEST_USER_ID,
                TodoConstants.BIZ_TYPE_TODO_CREATE, TEST_REQUEST_ID, TEST_ITEM_ID);
    }

    @Test
    void should_markFailed_when_release() {
        // Act
        idempotentService.release(buildUserContext(), TodoConstants.BIZ_TYPE_TODO_CREATE,
                TEST_REQUEST_ID, ErrorCode.TODO_STORAGE_ERROR.getCode());

        // Assert
        verify(todoRequestLogMapper).markFailed(TEST_TENANT_ID, TEST_USER_ID,
                TodoConstants.BIZ_TYPE_TODO_CREATE, TEST_REQUEST_ID, ErrorCode.TODO_STORAGE_ERROR.getCode());
    }

    /**
     * 构造当前用户上下文
     *
     * @return 用户上下文
     */
    private UserContext buildUserContext() {
        return new UserContext(TEST_USER_ID, TEST_TENANT_ID);
    }

    /**
     * 构造幂等记录
     *
     * @param procStatus 处理状态
     * @param itemId     业务主键
     * @return 幂等记录
     */
    private TodoRequestLogDO buildLog(TodoProcStatusEnum procStatus, long itemId) {
        TodoRequestLogDO log = new TodoRequestLogDO();
        log.setTenantId(TEST_TENANT_ID);
        log.setUserId(TEST_USER_ID);
        log.setRequestId(TEST_REQUEST_ID);
        log.setBizType(TodoConstants.BIZ_TYPE_TODO_CREATE);
        log.setItemId(itemId);
        log.setProcStatus(procStatus.getCode());
        log.setFailCode("");
        return log;
    }
}
