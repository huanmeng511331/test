package com.dtazziboot.todo.common.context;

/**
 * 操作人上下文：由登录态拦截器注入，业务代码不自行解析 Header
 *
 * @param userId   用户 ID，必须 > 0
 * @param tenantId 租户 ID，必须 > 0
 * @param traceId  链路追踪 ID
 * @author AiWork
 * @date 2026/12/14
 */
public record OperatorContext(Long userId, Long tenantId, String traceId) {

    /**
     * 构造并校验上下文
     *
     * @param userId   用户 ID
     * @param tenantId 租户 ID
     * @param traceId  链路追踪 ID
     * @return 操作人上下文
     * @throws IllegalArgumentException 用户 ID 或租户 ID 非法时抛出
     */
    public static OperatorContext of(Long userId, Long tenantId, String traceId) {
        if (userId == null || userId <= 0) {
            throw new IllegalArgumentException("userId 必须大于 0");
        }
        if (tenantId == null || tenantId <= 0) {
            throw new IllegalArgumentException("tenantId 必须大于 0");
        }
        return new OperatorContext(userId, tenantId, traceId);
    }
}
