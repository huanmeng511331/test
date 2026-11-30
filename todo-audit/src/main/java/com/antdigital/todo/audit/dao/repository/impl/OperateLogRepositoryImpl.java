package com.antdigital.todo.audit.dao.repository.impl;

import com.antdigital.todo.audit.dao.mapper.OperateLogMapper;
import com.antdigital.todo.audit.dao.repository.OperateLogRepository;
import com.antdigital.todo.audit.model.entity.OperateLogDO;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.stereotype.Repository;

/**
 * 操作日志仓储实现。
 */
@Repository
public class OperateLogRepositoryImpl implements OperateLogRepository {

    private static final int EXPECTED_AFFECTED_ROWS = 1;

    private final OperateLogMapper operateLogMapper;

    public OperateLogRepositoryImpl(OperateLogMapper operateLogMapper) {
        this.operateLogMapper = operateLogMapper;
    }

    @Override
    public void insert(OperateLogDO operateLogDO) {
        int affectedRows = operateLogMapper.insert(operateLogDO);
        if (affectedRows != EXPECTED_AFFECTED_ROWS) {
            throw new DataIntegrityViolationException("操作日志写入失败, affectedRows=" + affectedRows);
        }
    }
}
