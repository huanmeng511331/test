package com.dtazziboot.todo.service.impl;

import com.dtazziboot.todo.dao.entity.TodoRequestLogDO;
import com.dtazziboot.todo.dao.mapper.TodoRequestLogMapper;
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
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * 幂等键支撑服务单元测试
 *
 * @author AiWork
 * @date 2026/12/14
 */
@ExtendWith(MockitoExtension.class)
class TodoRequestLogServiceImplTest {

    private static final Long TENANT_ID = 1001L;
    private static final Long OWNER_ID = 2001L;
    private static final Long ITEM_ID = 3001L;
    private static final String REQUEST_ID = "8f1c2b7e-4d3a-4f6e-9a11-2c0f5d7b1e33";

    @Mock
    private TodoRequestLogMapper todoRequestLogMapper;

    @InjectMocks
    private TodoRequestLogServiceImpl todoRequestLogService;

    // ==================== queryByRequestId 测试 ====================

    @Test
    void should_returnRequestLog_when_recordExists() {
        // Arrange
        TodoRequestLogDO stored = new TodoRequestLogDO();
        stored.setId(1L);
        stored.setTenantId(TENANT_ID);
        stored.setOwnerId(OWNER_ID);
        stored.setRequestId(REQUEST_ID);
        stored.setItemId(ITEM_ID);
        when(todoRequestLogMapper.selectByRequestId(TENANT_ID, OWNER_ID, REQUEST_ID)).thenReturn(stored);

        // Act
        TodoRequestLogDO result = todoRequestLogService.queryByRequestId(TENANT_ID, OWNER_ID, REQUEST_ID);

        // Assert
        assertThat(result).isNotNull();
        assertThat(result.getItemId()).isEqualTo(ITEM_ID);
        assertThat(result.getRequestId()).isEqualTo(REQUEST_ID);
    }

    @Test
    void should_returnNull_when_recordNotExists() {
        // Arrange
        when(todoRequestLogMapper.selectByRequestId(TENANT_ID, OWNER_ID, REQUEST_ID)).thenReturn(null);

        // Act
        TodoRequestLogDO result = todoRequestLogService.queryByRequestId(TENANT_ID, OWNER_ID, REQUEST_ID);

        // Assert
        assertThat(result).isNull();
    }

    // ==================== register 测试 ====================

    @Test
    void should_registerRequestLog_when_registerSuccess() {
        // Arrange
        when(todoRequestLogMapper.insert(any(TodoRequestLogDO.class))).thenReturn(1);
        ArgumentCaptor<TodoRequestLogDO> captor = ArgumentCaptor.forClass(TodoRequestLogDO.class);

        // Act
        todoRequestLogService.register(TENANT_ID, OWNER_ID, REQUEST_ID, ITEM_ID);

        // Assert
        verify(todoRequestLogMapper).insert(captor.capture());
        assertThat(captor.getValue().getTenantId()).isEqualTo(TENANT_ID);
        assertThat(captor.getValue().getOwnerId()).isEqualTo(OWNER_ID);
        assertThat(captor.getValue().getRequestId()).isEqualTo(REQUEST_ID);
        assertThat(captor.getValue().getItemId()).isEqualTo(ITEM_ID);
    }

    @Test
    void should_propagateException_when_uniqueKeyConflict() {
        // Arrange
        when(todoRequestLogMapper.insert(any(TodoRequestLogDO.class)))
                .thenThrow(new DuplicateKeyException("uk_todo_request_log_req"));

        // Act & Assert - 冲突必须向上抛出，由调用方回滚后以独立事务回读
        assertThatThrownBy(() -> todoRequestLogService.register(TENANT_ID, OWNER_ID, REQUEST_ID, ITEM_ID))
                .as("唯一键冲突不可在此吞掉，否则当前事务已 rollback-only")
                .isInstanceOf(DuplicateKeyException.class);
    }
}
