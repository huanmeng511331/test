package com.antdigital.todo.audit.service.impl;

import com.antdigital.todo.audit.constant.AuditConstants;
import com.antdigital.todo.audit.dao.repository.OperateLogRepository;
import com.antdigital.todo.audit.enums.OperateResultEnum;
import com.antdigital.todo.audit.model.cmd.OperateLogCmd;
import com.antdigital.todo.audit.model.entity.OperateLogDO;
import com.antdigital.todo.audit.service.OperateLogService;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.constant.CommonConstants;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.common.metrics.MetricNames;
import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import io.micrometer.core.instrument.MeterRegistry;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.dao.DataAccessException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Propagation;
import org.springframework.transaction.annotation.Transactional;

import java.time.Clock;
import java.time.LocalDateTime;
import java.time.ZoneId;

/**
 * 操作日志服务实现。
 *
 * <p>与业务主记录同事务写入（传播行为 {@code REQUIRED}），写入失败抛 {@code AUDIT_001}
 * 由调用方事务回滚，禁止吞异常降级为「审计丢失但业务成功」。</p>
 *
 * <p>写入次数与失败次数分别上报 {@code audit.write.total} / {@code audit.write.fail}
 * （维度 {@code biz_type}），失败即意味着业务事务回滚，需按设计 §6.5 触发告警。</p>
 */
@Service
public class OperateLogServiceImpl implements OperateLogService {

    /** {@code detail} 字段最大字符数。 */
    public static final int DETAIL_MAX_LENGTH = AuditConstants.DETAIL_MAX_LENGTH;

    /** 摘要超长时的省略标记。 */
    public static final String TRUNCATED_SUFFIX = AuditConstants.TRUNCATED_SUFFIX;

    private static final Logger LOGGER = LoggerFactory.getLogger(OperateLogServiceImpl.class);

    private static final ZoneId BIZ_ZONE = ZoneId.of(CommonConstants.TIME_ZONE_ASIA_SHANGHAI);

    private final ObjectMapper objectMapper;

    private final OperateLogRepository operateLogRepository;

    private final Clock clock;

    private final MeterRegistry meterRegistry;

    /**
     * 生产装配入口：时间取东八区，审计时间与业务主记录口径一致（A11 / G14.4）。
     *
     * @param objectMapper         JSON 序列化器
     * @param operateLogRepository 操作日志仓储
     * @param meterRegistry        指标注册表
     */
    @Autowired
    public OperateLogServiceImpl(ObjectMapper objectMapper, OperateLogRepository operateLogRepository,
                                 MeterRegistry meterRegistry) {
        this(objectMapper, operateLogRepository, Clock.system(BIZ_ZONE), meterRegistry);
    }

    /**
     * 可注入时钟的构造器，便于单测固定时间。
     *
     * @param objectMapper         JSON 序列化器
     * @param operateLogRepository 操作日志仓储
     * @param clock                时钟
     * @param meterRegistry        指标注册表
     */
    public OperateLogServiceImpl(ObjectMapper objectMapper, OperateLogRepository operateLogRepository, Clock clock,
                                 MeterRegistry meterRegistry) {
        this.objectMapper = objectMapper;
        this.operateLogRepository = operateLogRepository;
        this.clock = clock;
        this.meterRegistry = meterRegistry;
    }

    @Override
    @Transactional(propagation = Propagation.REQUIRED, rollbackFor = Exception.class)
    public void record(OperateLogCmd cmd) {
        OperateLogDO operateLogDO = buildDO(cmd);
        String bizType = operateLogDO.getBizType();
        meterRegistry.counter(MetricNames.AUDIT_WRITE_TOTAL, MetricNames.TAG_BIZ_TYPE, bizType).increment();
        try {
            operateLogRepository.insert(operateLogDO);
        } catch (DataAccessException exception) {
            meterRegistry.counter(MetricNames.AUDIT_WRITE_FAIL, MetricNames.TAG_BIZ_TYPE, bizType).increment();
            LOGGER.error("操作日志写入失败, bizType={}, bizId={}", bizType, operateLogDO.getBizId(), exception);
            throw new BusinessException(ResultCodeEnum.AUDIT_001, exception);
        }
    }

    private OperateLogDO buildDO(OperateLogCmd cmd) {
        LocalDateTime now = LocalDateTime.now(clock);
        OperateLogDO operateLogDO = new OperateLogDO();
        operateLogDO.setBizType(defaultString(cmd.getBizType()));
        operateLogDO.setBizId(defaultString(cmd.getBizId()));
        operateLogDO.setOperateType(defaultString(cmd.getOperateType()));
        operateLogDO.setOperatorId(defaultString(cmd.getOperatorId()));
        operateLogDO.setOperatorName(defaultString(cmd.getOperatorName()));
        operateLogDO.setTenantId(defaultString(cmd.getTenantId()));
        operateLogDO.setRequestId(defaultString(cmd.getRequestId()));
        operateLogDO.setClientIp(defaultString(cmd.getClientIp()));
        operateLogDO.setOperateResult(cmd.getOperateResult() == null
                ? OperateResultEnum.SUCCESS.getCode() : cmd.getOperateResult());
        operateLogDO.setDetail(truncate(serializeDetail(cmd.getDetail())));
        operateLogDO.setDeleted(AuditConstants.NOT_DELETED);
        operateLogDO.setGmtCreate(now);
        operateLogDO.setGmtModified(now);
        return operateLogDO;
    }

    private String serializeDetail(Object detail) {
        if (detail == null) {
            return "";
        }
        if (detail instanceof String detailText) {
            return detailText;
        }
        try {
            return objectMapper.writeValueAsString(detail);
        } catch (JsonProcessingException exception) {
            LOGGER.warn("操作详情序列化失败，按空摘要落库, type={}", detail.getClass().getSimpleName());
            return "";
        }
    }

    /**
     * 截断超长摘要，最终长度不超过 {@link #DETAIL_MAX_LENGTH}。
     *
     * <p>省略标记本身占用字符位，故保留长度需扣减标记长度，否则结果会超出
     * {@code detail VARCHAR(2048)} 列宽并触发 {@code Data too long}（G11.2）。</p>
     *
     * @param detail 原始摘要
     * @return 不超过列宽的摘要
     */
    private String truncate(String detail) {
        if (detail.length() <= DETAIL_MAX_LENGTH) {
            return detail;
        }
        int keepLength = DETAIL_MAX_LENGTH - TRUNCATED_SUFFIX.length();
        return detail.substring(0, keepLength) + TRUNCATED_SUFFIX;
    }

    private String defaultString(String value) {
        return value == null ? "" : value;
    }
}
