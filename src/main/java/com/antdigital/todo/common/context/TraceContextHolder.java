package com.antdigital.todo.common.context;

import org.slf4j.MDC;

/**
 * 链路与调用者日志上下文：以 MDC 承载 traceId / tenantId / creator，供日志模板与异常日志取用。
 *
 * <p>请求处理结束必须清理，避免线程复用导致上下文串号。</p>
 *
 * @author AiWork
 */
public final class TraceContextHolder {

    /** MDC 中的链路标识键。 */
    public static final String MDC_TRACE_ID = "traceId";

    /** MDC 中的租户标识键。 */
    public static final String MDC_TENANT_ID = "tenantId";

    /** MDC 中的创建人键。 */
    public static final String MDC_CREATOR = "creator";

    private TraceContextHolder() {
        throw new IllegalStateException("Utility class");
    }

    /**
     * 写入链路标识；空白值视为缺失并清除。
     *
     * @param traceId 链路标识
     */
    public static void setTraceId(String traceId) {
        if (traceId == null || traceId.isBlank()) {
            MDC.remove(MDC_TRACE_ID);
            return;
        }
        MDC.put(MDC_TRACE_ID, traceId);
    }

    /**
     * 写入租户与创建人；入参为 null 时清除。
     *
     * @param invoker 调用者上下文
     */
    public static void setInvoker(InvokerContext invoker) {
        if (invoker == null) {
            clearInvoker();
            return;
        }
        MDC.put(MDC_TENANT_ID, invoker.tenantId());
        MDC.put(MDC_CREATOR, invoker.creator());
    }

    /**
     * 读取当前链路标识。
     *
     * @return 链路标识，未设置时为 null
     */
    public static String getTraceId() {
        return MDC.get(MDC_TRACE_ID);
    }

    /**
     * 读取当前租户标识。
     *
     * @return 租户标识，未设置时为 null
     */
    public static String getTenantId() {
        return MDC.get(MDC_TENANT_ID);
    }

    /**
     * 读取当前创建人。
     *
     * @return 创建人，未设置时为 null
     */
    public static String getCreator() {
        return MDC.get(MDC_CREATOR);
    }

    /**
     * 清理链路标识。
     */
    public static void clearTraceId() {
        MDC.remove(MDC_TRACE_ID);
    }

    /**
     * 清理租户与创建人。
     */
    public static void clearInvoker() {
        MDC.remove(MDC_TENANT_ID);
        MDC.remove(MDC_CREATOR);
    }
}
