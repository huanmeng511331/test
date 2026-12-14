package com.dtazziboot.todo.common.util;

/**
 * 请求 Header 解析工具
 *
 * @author AiWork
 * @date 2026/12/14
 */
public final class RequestUtil {

    /**
     * 用户 ID 请求头（网关注入）
     */
    public static final String HEADER_USER_ID = "X-User-Id";

    /**
     * 租户 ID 请求头（网关注入）
     */
    public static final String HEADER_TENANT_ID = "X-Tenant-Id";

    /**
     * 链路追踪 ID 请求头
     */
    public static final String HEADER_TRACE_ID = "X-Trace-Id";

    private RequestUtil() {
        throw new IllegalStateException("工具类不允许实例化");
    }

    /**
     * 解析正整数 Header，非法或缺失返回 null
     *
     * @param value Header 原始值
     * @return 正整数，非法返回 null
     */
    public static Long parsePositiveLong(String value) {
        if (value == null || value.isBlank()) {
            return null;
        }
        try {
            long parsed = Long.parseLong(value.trim());
            return parsed > 0 ? parsed : null;
        } catch (NumberFormatException e) {
            return null;
        }
    }
}
