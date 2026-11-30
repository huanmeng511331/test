package com.antdigital.todo.audit.dao.mapper;

import com.antdigital.todo.audit.model.entity.OperateLogDO;
import org.apache.ibatis.annotations.Mapper;

/**
 * 操作日志表 {@code biz_operate_log} 的数据访问接口。
 */
@Mapper
public interface OperateLogMapper {

    /**
     * 插入一条操作日志。
     *
     * @param operateLogDO 操作日志数据对象
     * @return 影响行数
     */
    int insert(OperateLogDO operateLogDO);
}
