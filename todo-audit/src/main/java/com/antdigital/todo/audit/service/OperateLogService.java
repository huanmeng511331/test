package com.antdigital.todo.audit.service;

import com.antdigital.todo.audit.model.cmd.OperateLogCmd;

/**
 * 操作日志服务。
 */
public interface OperateLogService {

    /**
     * 在调用方事务内写入一条操作日志。
     *
     * @param cmd 操作日志写入命令
     */
    void record(OperateLogCmd cmd);
}
