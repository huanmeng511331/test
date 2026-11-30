package com.antdigital.todo.audit.service.impl;

import com.antdigital.todo.audit.dao.repository.OperateLogRepository;
import com.antdigital.todo.audit.enums.OperateBizTypeEnum;
import com.antdigital.todo.audit.enums.OperateResultEnum;
import com.antdigital.todo.audit.enums.OperateTypeEnum;
import com.antdigital.todo.audit.model.cmd.OperateLogCmd;
import com.antdigital.todo.audit.model.entity.OperateLogDO;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.common.metrics.MetricNames;
import com.fasterxml.jackson.databind.ObjectMapper;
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
import org.springframework.dao.DataAccessResourceFailureException;

import java.util.Map;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.verify;

/**
 * 操作日志写入服务测试。
 */
@ExtendWith(MockitoExtension.class)
class OperateLogServiceImplTest {

    private static final String BIZ_ID = "1024";
    private static final String TASK_NAME = "整理季度预算初稿";

    @Mock
    private OperateLogRepository operateLogRepository;

    @Captor
    private ArgumentCaptor<OperateLogDO> operateLogCaptor;

    private final MeterRegistry meterRegistry = new SimpleMeterRegistry();

    private OperateLogServiceImpl operateLogService;

    @BeforeEach
    void setUp() {
        operateLogService = new OperateLogServiceImpl(new ObjectMapper(), operateLogRepository, meterRegistry);
    }

    @Test
    @DisplayName("创建日志写入成功时兜底空字段并序列化摘要")
    void should_fillDefaultsAndSerializeDetail_when_recordSuccess() {
        // Arrange
        OperateLogCmd cmd = buildCmd();
        cmd.setOperatorName(null);
        cmd.setClientIp(null);
        cmd.setRequestId(null);
        cmd.setDetail(Map.of("taskName", TASK_NAME, "status", 0, "source", "oneapi"));

        // Act
        operateLogService.record(cmd);

        // Assert
        verify(operateLogRepository).insert(operateLogCaptor.capture());
        OperateLogDO saved = operateLogCaptor.getValue();
        assertThat(saved.getBizType()).isEqualTo(OperateBizTypeEnum.TODO_TASK.getCode());
        assertThat(saved.getBizId()).isEqualTo(BIZ_ID);
        assertThat(saved.getOperateType()).isEqualTo(OperateTypeEnum.CREATE.getCode());
        assertThat(saved.getOperatorName()).isEmpty();
        assertThat(saved.getClientIp()).isEmpty();
        assertThat(saved.getRequestId()).isEmpty();
        assertThat(saved.getOperateResult()).isEqualTo(OperateResultEnum.SUCCESS.getCode());
        assertThat(saved.getDetail()).contains(TASK_NAME).startsWith("{").endsWith("}");
        assertThat(saved.getGmtCreate()).isNotNull();
        assertThat(saved.getDeleted()).isEqualTo(0);
    }

    @Test
    @DisplayName("操作结果为空时按成功落库")
    void should_defaultSuccess_when_operateResultIsNull() {
        // Arrange
        OperateLogCmd cmd = buildCmd();
        cmd.setOperateResult(null);

        // Act
        operateLogService.record(cmd);

        // Assert
        verify(operateLogRepository).insert(operateLogCaptor.capture());
        assertThat(operateLogCaptor.getValue().getOperateResult())
                .isEqualTo(OperateResultEnum.SUCCESS.getCode());
    }

    @Test
    @DisplayName("摘要超过 2048 字符时截断并追加省略标记")
    void should_truncateDetail_when_detailTooLong() {
        // Arrange
        OperateLogCmd cmd = buildCmd();
        cmd.setDetail("a".repeat(OperateLogServiceImpl.DETAIL_MAX_LENGTH + 10));

        // Act
        operateLogService.record(cmd);

        // Assert
        verify(operateLogRepository).insert(operateLogCaptor.capture());
        String detail = operateLogCaptor.getValue().getDetail();
        assertThat(detail).hasSize(OperateLogServiceImpl.DETAIL_MAX_LENGTH);
        assertThat(detail).endsWith(OperateLogServiceImpl.TRUNCATED_SUFFIX);
    }

    @Test
    @DisplayName("摘要序列化失败时置空串且不阻断主流程")
    void should_writeEmptyDetail_when_serializeFailed() {
        // Arrange
        OperateLogCmd cmd = buildCmd();
        cmd.setDetail(new Object());

        // Act
        operateLogService.record(cmd);

        // Assert
        verify(operateLogRepository).insert(operateLogCaptor.capture());
        assertThat(operateLogCaptor.getValue().getDetail()).isEmpty();
    }

    @Test
    @DisplayName("数据库写入异常时抛出 AUDIT_001")
    void should_throwAudit001_when_insertFailed() {
        // Arrange
        OperateLogCmd cmd = buildCmd();
        doThrow(new DataAccessResourceFailureException("db down"))
                .when(operateLogRepository).insert(any(OperateLogDO.class));

        // Act & Assert
        assertThatThrownBy(() -> operateLogService.record(cmd))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.AUDIT_001);
        assertThat(meterRegistry.counter(MetricNames.AUDIT_WRITE_TOTAL,
                MetricNames.TAG_BIZ_TYPE, OperateBizTypeEnum.TODO_TASK.getCode()).count()).isEqualTo(1.0d);
        assertThat(meterRegistry.counter(MetricNames.AUDIT_WRITE_FAIL,
                MetricNames.TAG_BIZ_TYPE, OperateBizTypeEnum.TODO_TASK.getCode()).count()).isEqualTo(1.0d);
    }

    private OperateLogCmd buildCmd() {
        OperateLogCmd cmd = new OperateLogCmd();
        cmd.setBizType(OperateBizTypeEnum.TODO_TASK.getCode());
        cmd.setBizId(BIZ_ID);
        cmd.setOperateType(OperateTypeEnum.CREATE.getCode());
        cmd.setOperatorId("U10086");
        cmd.setOperatorName("张三");
        cmd.setTenantId("T0001");
        cmd.setRequestId("9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68");
        cmd.setOperateResult(OperateResultEnum.SUCCESS.getCode());
        cmd.setClientIp("10.1.2.3");
        return cmd;
    }
}
