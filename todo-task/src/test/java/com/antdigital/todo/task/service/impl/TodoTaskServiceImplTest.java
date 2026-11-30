package com.antdigital.todo.task.service.impl;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.common.id.RequestIdResolver;
import com.antdigital.todo.common.metrics.MetricNames;
import com.antdigital.todo.task.converter.TodoTaskConverter;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import com.antdigital.todo.task.service.TaskCreateGate;
import com.antdigital.todo.task.service.TodoTaskIdempotentGuard;
import com.antdigital.todo.task.service.TodoTaskRateLimiter;
import com.antdigital.todo.task.service.TodoTaskValidator;
import io.micrometer.core.instrument.MeterRegistry;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.Captor;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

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
 * 待办创建服务编排测试（事务外的准入、校验与幂等探测）。
 */
@ExtendWith(MockitoExtension.class)
class TodoTaskServiceImplTest {

    private static final String REQUEST_ID = "9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68";
    private static final String GENERATED_REQUEST_ID = "3c7d5e1f9a2b4c6d8e0f1a3b5c7d9e0f";
    private static final String TASK_NAME = "整理季度预算初稿";
    private static final String TASK_DESC = "汇总三个业务线的费用明细，周四前发给财务接口人";
    private static final String USER_ID = "U10086";
    private static final String USER_NAME = "张三";
    private static final String TENANT_ID = "T0001";
    private static final String CLIENT_IP = "10.1.2.3";
    private static final String TASK_ID = "1024";

    @Mock
    private TaskCreateGate taskCreateGate;

    @Mock
    private TodoTaskRateLimiter todoTaskRateLimiter;

    @Mock
    private TodoTaskValidator todoTaskValidator;

    @Mock
    private TodoTaskIdempotentGuard todoTaskIdempotentGuard;

    @Mock
    private TodoTaskPersister todoTaskPersister;

    @Mock
    private RequestIdResolver requestIdResolver;

    @Captor
    private ArgumentCaptor<TodoTaskDO> taskCaptor;

    private final MeterRegistry meterRegistry = new SimpleMeterRegistry();

    private TodoTaskServiceImpl todoTaskService;
    private OperatorContext operator;

    @BeforeEach
    void setUp() {
        Clock fixedClock = Clock.fixed(Instant.parse("2026-11-30T02:21:35Z"), ZoneId.of("Asia/Shanghai"));
        todoTaskService = new TodoTaskServiceImpl(taskCreateGate, todoTaskRateLimiter, todoTaskValidator,
                todoTaskIdempotentGuard, todoTaskPersister, requestIdResolver,
                new TodoTaskConverter(fixedClock), meterRegistry);
        operator = new OperatorContext(USER_ID, USER_NAME, TENANT_ID, CLIENT_IP);
    }

    @Test
    @DisplayName("正常创建时按登录态组装记录并交给落库执行器")
    void should_persistTaskWithOperator_when_requestValid() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd();
        TodoTaskVO created = buildVo();
        when(requestIdResolver.resolve(REQUEST_ID)).thenReturn(REQUEST_ID);
        when(todoTaskIdempotentGuard.findReplay(TENANT_ID, USER_ID, REQUEST_ID)).thenReturn(Optional.empty());
        when(todoTaskPersister.persist(any(TodoTaskDO.class), eq(operator), eq(REQUEST_ID))).thenReturn(created);

        // Act
        TodoTaskVO result = todoTaskService.createTask(cmd, operator);

        // Assert
        assertThat(result).isSameAs(created);
        verify(taskCreateGate).check(operator);
        verify(todoTaskRateLimiter).acquire(operator);
        verify(todoTaskValidator).validate(cmd);
        verify(todoTaskPersister).persist(taskCaptor.capture(), eq(operator), eq(REQUEST_ID));
        TodoTaskDO persistedTask = taskCaptor.getValue();
        assertThat(persistedTask.getTaskName()).isEqualTo(TASK_NAME);
        assertThat(persistedTask.getTaskDesc()).isEqualTo(TASK_DESC);
        assertThat(persistedTask.getStatus()).isEqualTo(0);
        assertThat(persistedTask.getCreatorId()).isEqualTo(USER_ID);
        assertThat(persistedTask.getCreatorName()).isEqualTo(USER_NAME);
        assertThat(persistedTask.getTenantId()).isEqualTo(TENANT_ID);
        assertThat(persistedTask.getRequestId()).isEqualTo(REQUEST_ID);
        assertThat(persistedTask.getDeleted()).isEqualTo(0);
    }

    @Test
    @DisplayName("未传幂等标识时使用服务端生成值落库")
    void should_useGeneratedRequestId_when_requestIdAbsent() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd();
        cmd.setRequestId(null);
        when(requestIdResolver.resolve(null)).thenReturn(GENERATED_REQUEST_ID);
        when(todoTaskIdempotentGuard.findReplay(TENANT_ID, USER_ID, GENERATED_REQUEST_ID))
                .thenReturn(Optional.empty());
        when(todoTaskPersister.persist(any(TodoTaskDO.class), eq(operator), eq(GENERATED_REQUEST_ID)))
                .thenReturn(buildVo());

        // Act
        todoTaskService.createTask(cmd, operator);

        // Assert
        assertThat(cmd.getRequestId()).isEqualTo(GENERATED_REQUEST_ID);
        verify(todoTaskPersister).persist(taskCaptor.capture(), eq(operator), eq(GENERATED_REQUEST_ID));
        assertThat(taskCaptor.getValue().getRequestId()).isEqualTo(GENERATED_REQUEST_ID);
    }

    @Test
    @DisplayName("命中幂等时直接返回已有记录且不落库")
    void should_returnExistingTask_when_idempotentHit() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd();
        TodoTaskVO existing = buildVo();
        when(requestIdResolver.resolve(REQUEST_ID)).thenReturn(REQUEST_ID);
        when(todoTaskIdempotentGuard.findReplay(TENANT_ID, USER_ID, REQUEST_ID)).thenReturn(Optional.of(existing));

        // Act
        TodoTaskVO result = todoTaskService.createTask(cmd, operator);

        // Assert
        assertThat(result).isSameAs(existing);
        verify(todoTaskPersister, never()).persist(any(TodoTaskDO.class), any(), any());
        assertThat(meterRegistry.counter(MetricNames.TODO_TASK_CREATE_IDEMPOTENT_HIT,
                MetricNames.TAG_TENANT_ID, TENANT_ID).count()).isEqualTo(1.0d);
        assertThat(meterRegistry.counter(MetricNames.TODO_TASK_CREATE_RESULT,
                MetricNames.TAG_CODE, ResultCodeEnum.OK.getCode()).count()).isEqualTo(1.0d);
    }

    @Test
    @DisplayName("触发限流时抛出 TODO_008 且不落库")
    void should_throwTodo008_when_rateLimited() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd();
        doThrow(new BusinessException(ResultCodeEnum.TODO_008)).when(todoTaskRateLimiter).acquire(operator);

        // Act & Assert
        assertThatThrownBy(() -> todoTaskService.createTask(cmd, operator))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_008);
        verify(todoTaskPersister, never()).persist(any(TodoTaskDO.class), any(), any());
        assertThat(meterRegistry.counter(MetricNames.TODO_TASK_CREATE_RATE_LIMITED,
                MetricNames.TAG_TENANT_ID, TENANT_ID).count()).isEqualTo(1.0d);
        assertThat(meterRegistry.counter(MetricNames.TODO_TASK_CREATE_RESULT,
                MetricNames.TAG_CODE, ResultCodeEnum.TODO_008.getCode()).count()).isEqualTo(1.0d);
    }

    @Test
    @DisplayName("功能开关关闭时抛出 TODO_009 且不落库")
    void should_throwTodo009_when_switchClosed() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd();
        doThrow(new BusinessException(ResultCodeEnum.TODO_009)).when(taskCreateGate).check(operator);

        // Act & Assert
        assertThatThrownBy(() -> todoTaskService.createTask(cmd, operator))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_009);
        verify(todoTaskPersister, never()).persist(any(TodoTaskDO.class), any(), any());
    }

    @Test
    @DisplayName("入参校验失败时异常透传且不探测幂等、不落库")
    void should_propagateTodo002_when_taskNameInvalid() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd();
        when(requestIdResolver.resolve(REQUEST_ID)).thenReturn(REQUEST_ID);
        doThrow(new BusinessException(ResultCodeEnum.TODO_002)).when(todoTaskValidator).validate(cmd);

        // Act & Assert
        assertThatThrownBy(() -> todoTaskService.createTask(cmd, operator))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_002);
        verify(todoTaskIdempotentGuard, never()).findReplay(any(), any(), any());
        verify(todoTaskPersister, never()).persist(any(TodoTaskDO.class), any(), any());
    }

    private TodoTaskCreateCmd buildCmd() {
        TodoTaskCreateCmd cmd = new TodoTaskCreateCmd();
        cmd.setTaskName(TASK_NAME);
        cmd.setTaskDesc(TASK_DESC);
        cmd.setRequestId(REQUEST_ID);
        return cmd;
    }

    private TodoTaskVO buildVo() {
        TodoTaskVO vo = new TodoTaskVO();
        vo.setId(TASK_ID);
        vo.setTaskName(TASK_NAME);
        vo.setTaskDesc(TASK_DESC);
        vo.setStatus(0);
        vo.setCreatorId(USER_ID);
        vo.setCreatorName(USER_NAME);
        vo.setTenantId(TENANT_ID);
        vo.setGmtCreate("2026-11-30 10:21:35");
        return vo;
    }
}
