package com.dtazziboot.todo.todo.dao.mapper;

import com.dtazziboot.todo.todo.dao.entity.TodoRequestLogDO;
import org.apache.ibatis.annotations.Mapper;
import org.apache.ibatis.annotations.Param;

/**
 * 创建请求幂等记录数据访问接口
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Mapper
public interface TodoRequestLogMapper {

    /**
     * 插入一条处理中的幂等记录
     *
     * @param record 幂等记录
     * @return 影响行数
     */
    int insert(TodoRequestLogDO record);

    /**
     * 按幂等键查询幂等记录
     *
     * @param tenantId  租户标识
     * @param userId    用户标识
     * @param bizType   幂等业务类型
     * @param requestId 幂等键
     * @return 幂等记录，不存在时返回 null
     */
    TodoRequestLogDO selectByKey(@Param("tenantId") long tenantId,
                                 @Param("userId") String userId,
                                 @Param("bizType") String bizType,
                                 @Param("requestId") String requestId);

    /**
     * 将幂等记录置为成功
     *
     * @param tenantId  租户标识
     * @param userId    用户标识
     * @param bizType   幂等业务类型
     * @param requestId 幂等键
     * @param itemId    生成的待办业务主键
     * @return 影响行数
     */
    int markSuccess(@Param("tenantId") long tenantId,
                    @Param("userId") String userId,
                    @Param("bizType") String bizType,
                    @Param("requestId") String requestId,
                    @Param("itemId") long itemId);

    /**
     * 将幂等记录置为失败
     *
     * @param tenantId  租户标识
     * @param userId    用户标识
     * @param bizType   幂等业务类型
     * @param requestId 幂等键
     * @param failCode  失败错误码
     * @return 影响行数
     */
    int markFailed(@Param("tenantId") long tenantId,
                   @Param("userId") String userId,
                   @Param("bizType") String bizType,
                   @Param("requestId") String requestId,
                   @Param("failCode") String failCode);
}
