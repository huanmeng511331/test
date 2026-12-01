package com.dtazziboot.todo.support.identity;

/**
 * 当前登录用户上下文，由网关透传的身份头解析得到
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class UserContext {

    /**
     * 用户唯一标识
     */
    private final String userId;

    /**
     * 租户标识
     */
    private final long tenantId;

    public UserContext(String userId, long tenantId) {
        this.userId = userId;
        this.tenantId = tenantId;
    }

    public String getUserId() {
        return userId;
    }

    public long getTenantId() {
        return tenantId;
    }

    @Override
    public String toString() {
        return "UserContext{userId='" + maskUserId(userId) + "', tenantId=" + tenantId + '}';
    }

    /**
     * 对 userId 做脱敏，仅保留首尾字符
     *
     * @param rawUserId 原始用户标识
     * @return 脱敏后的用户标识
     */
    private static String maskUserId(String rawUserId) {
        if (rawUserId == null || rawUserId.length() <= 2) {
            return "***";
        }
        return rawUserId.charAt(0) + "***" + rawUserId.charAt(rawUserId.length() - 1);
    }
}
