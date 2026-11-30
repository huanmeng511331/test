package com.antdigital.todo.task.service.impl;

import com.antdigital.todo.audit.model.cmd.OperateLogCmd;
import com.antdigital.todo.audit.service.OperateLogService;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.task.converter.TodoTaskConverter;
import com.antdigital.todo.task.dao.repository.TodoTaskRepository;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TodoTaskIdempotentGuard;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.Captor;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.dao.DataAccessResourceFailureException;
import org.springframework.dao.DuplicateKeyException;

import java.time.Clock;
import java.time.Instant;
import java.time.ZoneId;
import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

/**
 * 待办落库执行器测试（事务内写入主记录与操作日志）。
 */
@ExtendWith(MockitoExtension.class)
class TodoTaskPersisterTest {

    private static final String REQUEST_ID = "9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68";
    private static final String TASK_NAME = "整理季度预算初稿";
    private static final String USER_ID = "U10086";
    private static final String USER_NAME = "张三";
    private static final String TENANT_ID = "T0001";
    private static final String CLIENT_IP = "10.1.2.3";
    private static final long TASK_ID = 1024L;
    private static final String EXPECTED_GMT_CREATE = "2026-11-30 10:21:35";

    @Mock
    private TodoTaskRepository todoTaskRepository;

    @Mock
    private TodoTaskIdempotentGuard todoTaskIdempotentGuard;

    @Mock
    private OperateLogService operateLogService;

    @Captor
    private ArgumentCaptor<OperateLogCmd> auditCaptor;

    private TodoTaskPersister todoTaskPersister;
    private OperatorContext operator;
    private TodoTaskConverter todoTaskConverter;

    @BeforeEach
    void setUp() {
        Clock fixedClock = Clock.fixed(Instant.parse("2026-11-30T02:21:35Z"), ZoneId.of("Asia/Shanghai"));
        todoTaskConverter = new TodoTaskConverter(fixedClock);
        todoTaskPersister = new TodoTaskPersister(todoTaskRepository, todoTaskIdempotentGuard, operateLogService,
                todoTaskConverter);
        operator = new OperatorContext(USER_ID, USER_NAME, TENANT_ID, CLIENT_IP);
    }

    @Test
    @DisplayName("写入主记录后在同事务内写审计并回显完整记录")
    void should_insertTaskAndAudit_when_persistSuccess() {
        // Arrange
        TodoTaskDO task = buildTask();
        when(todoTaskRepository.insert(task)).thenReturn(TASK_ID);

        // Act
        TodoTaskVO result = todoTaskPersister.persist(task, operator, REQUEST_ID);

        // Assert
        assertThat(result.getId()).isEqualTo(String.valueOf(TASK_ID));
        assertThat(result.getTaskName()).isEqualTo(TASK_NAME);
        assertThat(result.getStatus()).isEqualTo(0);
        assertThat(result.getCreatorId()).isEqualTo(USER_ID);
        assertThat(result.getGmtCreate()).isEqualTo(EXPECTED_GMT_CREATE);
        assertThat(task.getId()).isEqualTo(TASK_ID);
        verify(operateLogService).record(auditCaptor.capture());
        OperateLogCmd auditCmd = auditCaptor.getValue();
        assertThat(auditCmd.getBizType()).isEqualTo("TODO_TASK");
        assertThat(auditCmd.getBizId()).isEqualTo(String.valueOf(TASK_ID));
        assertThat(auditCmd.getOperateType()).isEqualTo("CREATE");
        assertThat(auditCmd.getOperatorId()).isEqualTo(USER_ID);
        assertThat(auditCmd.getRequestId()).isEqualTo(REQUEST_ID);
    }

    @Test
    @DisplayName("唯一键冲突时按幂等键重查并返回已有记录，不重复写审计")
    void should_returnExistingTask_when_duplicateKeyConflict() {
        // Arrange
        TodoTaskDO task = buildTask();
        TodoTaskVO existing = buildExistingVo();
        when(todoTaskRepository.insert(task)).thenThrow(new DuplicateKeyException("uk_biz_todo_task_req"));
        when(todoTaskIdempotentGuard.findReplay(TENANT_ID, USER_ID, REQUEST_ID)).thenReturn(Optional.of(existing));

        // Act
        TodoTaskVO result = todoTaskPersister.persist(task, operator, REQUEST_ID);

        // Assert
        assertThat(result).isSameAs(existing);
        verify(operateLogService, never()).record(any());
    }

    @Test
    @DisplayName("唯一键冲突且重查为空时返回 TODO_006")
    void should_throwTodo006_when_duplicateKeyAndReplayMissing() {
        // Arrange
        TodoTaskDO task = buildTask();
        when(todoTaskRepository.insert(task)).thenThrow(new DuplicateKeyException("uk_biz_todo_task_req"));
        when(todoTaskIdempotentGuard.findReplay(TENANT_ID, USER_ID, REQUEST_ID)).thenReturn(Optional.empty());

        // Act & Assert
        assertThatThrownBy(() -> todoTaskPersister.persist(task, operator, REQUEST_ID))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_006);
        verify(operateLogService, never()).record(any());
    }

    @Test
    @DisplayName("数据库异常时返回 TODO_006 且不写审计")
    void should_throwTodo006_when_databaseFailed() {
        // Arrange
        TodoTaskDO task = buildTask();
        when(todoTaskRepository.insert(task)).thenThrow(new DataAccessResourceFailureException("db down"));

        // Act & Assert
        assertThatThrownBy(() -> todoTaskPersister.persist(task, operator, REQUEST_ID))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_006);
        verify(operateLogService, never()).record(any());
    }

    @Test
    @DisplayName("审计写入失败时返回 TODO_007 触发整体回滚")
    void should_throwTodo007_when_auditFailed() {
        // Arrange
        TodoTaskDO task = buildTask();
        when(todoTaskRepository.insert(task)).thenReturn(TASK_ID);
        doThrow(new BusinessException(ResultCodeEnum.AUDIT_001)).when(operateLogService).record(any());

        // Act & Assert
        assertThatThrownBy(() -> todoTaskPersister.persist(task, operator, REQUEST_ID))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_007);
        verify(todoTaskRepository).insert(task);
        verify(operateLogService).record(any());
    }

    private TodoTaskDO buildTask() {
        TodoTaskDO task = new TodoTaskDO();
        task.setTaskName(TASK_NAME);
        task.setTaskDesc("汇总明细");
        task.setStatus(0);
        task.setCreatorId(USER_ID);
        task.setCreatorName(USER_NAME);
        task.setTenantId(TENANT_ID);
        task.setRequestId(REQUEST_ID);
        task.setDeleted(0);
        task.setGmtCreate(todoTaskConverter.toDO(buildCmd(), operator, REQUEST_ID).getGmtCreate());
        task.setGmtModified(task.getGmtCreate());
        return task;
    }

    private TodoTaskCreateCmd buildCmd() {
        TodoTaskCreateCmd cmd = new TodoTaskCreateCmd();
        cmd.setTaskName(TASK_NAME);
        cmd.setTaskDesc("汇总明细");
        cmd.setRequestId(REQUEST_ID);
        return cmd;
    }

    private TodoTaskVO buildExistingVo() {
        TodoTaskVO vo = new TodoTaskVO();
        vo.setId(String.valueOf(TASK_ID));
        vo.setTaskName(TASK_NAME);
        vo.setStatus(0);
        vo.setCreatorId(USER_ID);
        vo.setTenantId(TENANT_ID);
        vo.setGmtCreate(EXPECTED_GMT_CREATE);
        return vo;
    }
}
