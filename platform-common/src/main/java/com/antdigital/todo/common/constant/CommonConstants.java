package com.antdigital.todo.common.constant;

/**
 * 公共常量：统一认证网关透传的请求头与接口前缀。
 */
public final class CommonConstants {

    /** 用户 ID 请求头（网关注入，应用只读）。 */
    public static final String HEADER_USER_ID = "X-User-Id";

    /** 用户显示名请求头（网关注入，可为空）。 */
    public static final String HEADER_USER_NAME = "X-User-Name";

    /** 租户 ID 请求头（网关注入，应用只读）。 */
    public static final String HEADER_TENANT_ID = "X-Tenant-Id";

    /** 客户端真实 IP 请求头。 */
    public static final String HEADER_CLIENT_IP = "X-Client-Ip";

    /** 链路追踪标识请求头。 */
    public static final String HEADER_TRACE_ID = "X-Trace-Id";

    /** 链路追踪标识在日志上下文（MDC）中的键名。 */
    public static final String MDC_TRACE_ID = "traceId";

    /** 业务统一时区：东八区。 */
    public static final String TIME_ZONE_ASIA_SHANGHAI = "Asia/Shanghai";

    /** 需要登录态的业务接口前缀。 */
    public static final String API_PATH_PREFIX = "/api";

    private CommonConstants() {
        throw new IllegalStateException("Utility class");
    }
}
