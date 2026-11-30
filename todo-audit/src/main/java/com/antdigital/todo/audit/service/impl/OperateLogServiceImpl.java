package com.antdigital.todo.audit.service.impl;

import com.antdigital.todo.audit.constant.AuditConstants;
import com.antdigital.todo.audit.dao.repository.OperateLogRepository;
import com.antdigital.todo.audit.enums.OperateResultEnum;
import com.antdigital.todo.audit.model.cmd.OperateLogCmd;
import com.antdigital.todo.audit.model.entity.OperateLogDO;
import com.antdigital.todo.audit.service.OperateLogService;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.dao.DataAccessException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Propagation;
import org.springframework.transaction.annotation.Transactional;

import java.time.Clock;
import java.time.LocalDateTime;

/**
 * 操作日志服务实现。
 *
 * <p>与业务主记录同事务写入（传播行为 {@code REQUIRED}），写入失败抛 {@code AUDIT_001}
 * 由调用方事务回滚，禁止吞异常降级为「审计丢失但业务成功」。</p>
 */
@Service
public class OperateLogServiceImpl implements OperateLogService {

    /** {@code detail} 字段最大字符数。 */
    public static final int DETAIL_MAX_LENGTH = AuditConstants.DETAIL_MAX_LENGTH;

    /** 摘要超长时的省略标记。 */
    public static final String TRUNCATED_SUFFIX = AuditConstants.TRUNCATED_SUFFIX;

    private static final Logger LOGGER = LoggerFactory.getLogger(OperateLogServiceImpl.class);

    private final ObjectMapper objectMapper;

    private final OperateLogRepository operateLogRepository;

    private final Clock clock;

    @Autowired
    public OperateLogServiceImpl(ObjectMapper objectMapper, OperateLogRepository operateLogRepository) {
        this(objectMapper, operateLogRepository, Clock.systemDefaultZone());
    }

    public OperateLogServiceImpl(ObjectMapper objectMapper, OperateLogRepository operateLogRepository, Clock clock) {
        this.objectMapper = objectMapper;
        this.operateLogRepository = operateLogRepository;
        this.clock = clock;
    }

    @Override
    @Transactional(propagation = Propagation.REQUIRED, rollbackFor = Exception.class)
    public void record(OperateLogCmd cmd) {
        OperateLogDO operateLogDO = buildDO(cmd);
        try {
            operateLogRepository.insert(operateLogDO);
        } catch (DataAccessException exception) {
            LOGGER.error("操作日志写入失败, bizType={}, bizId={}", operateLogDO.getBizType(), operateLogDO.getBizId(),
                    exception);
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

    private String truncate(String detail) {
        if (detail.length() <= DETAIL_MAX_LENGTH) {
            return detail;
        }
        return detail.substring(0, DETAIL_MAX_LENGTH) + TRUNCATED_SUFFIX;
    }

    private String defaultString(String value) {
        return value == null ? "" : value;
    }
}
