package com.antdigital.todo.common.constant;

/**
 * Web 层常量：登录态请求头与拦截路径。
 *
 * <p>登录态由平台统一网关校验后，以请求头形式透传给应用，应用侧不接受前端传参。
 * 应用仅可由网关访问，网关必须剥离外部请求携带的同名头（{@code S8.1} 信任边界）。</p>
 *
 * @author AiWork
 */
public final class WebConstants {

    /** 租户标识请求头。 */
    public static final String HEADER_TENANT_ID = "X-Tenant-Id";

    /** 创建人请求头。 */
    public static final String HEADER_USER_ID = "X-User-Id";

    /** 链路标识请求头，由网关生成；缺失或非法时应用重新生成。 */
    public static final String HEADER_TRACE_ID = "X-Trace-Id";

    /** 需登录态校验的接口路径。 */
    public static final String API_PATH_PATTERN = "/api/**";

    /** 运维探针路径，免登录态。 */
    public static final String HEALTH_PATH = "/api/health";

    /** 租户标识最大长度。 */
    public static final int TENANT_ID_MAX_LEN = 32;

    /** 创建人最大长度。 */
    public static final int CREATOR_MAX_LEN = 64;

    /** 链路标识最小长度。 */
    public static final int TRACE_ID_MIN_LEN = 8;

    /** 链路标识最大长度。 */
    public static final int TRACE_ID_MAX_LEN = 64;

    private WebConstants() {
        throw new IllegalStateException("Utility class");
    }
}
