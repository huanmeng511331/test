package com.antdigital.todo.audit.dao.repository;

import com.antdigital.todo.audit.model.entity.OperateLogDO;

/**
 * 操作日志仓储。
 */
public interface OperateLogRepository {

    /**
     * 插入一条操作日志。
     *
     * @param operateLogDO 操作日志数据对象
     */
    void insert(OperateLogDO operateLogDO);
}
