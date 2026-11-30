package com.antdigital.todo.common.context;

import org.springframework.util.StringUtils;

/**
 * 操作人上下文（请求级内存对象，不持久化）。
 *
 * @param userId   用户 ID
 * @param userName 用户显示名
 * @param tenantId 租户 ID
 * @param clientIp 客户端真实 IP
 */
public record OperatorContext(String userId, String userName, String tenantId, String clientIp) {

    /**
     * 规范化空值，避免下游出现 null 拼接。
     */
    public OperatorContext {
        userId = userId == null ? "" : userId;
        userName = userName == null ? "" : userName;
        tenantId = tenantId == null ? "" : tenantId;
        clientIp = clientIp == null ? "" : clientIp;
    }

    /**
     * 判断登录态是否完整（用户 ID 与租户 ID 均非空）。
     *
     * @return 完整返回 {@code true}
     */
    public boolean complete() {
        return StringUtils.hasText(userId) && StringUtils.hasText(tenantId);
    }
}
