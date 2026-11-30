package com.antdigital.todo.common.context;

/**
 * 操作人上下文的请求级持有器。
 *
 * <p>由登录态过滤器在请求进入时绑定、请求结束（含异常）在 finally 中清理，
 * 避免线程复用串号。</p>
 */
public final class OperatorContextHolder {

    private static final ThreadLocal<OperatorContext> CONTEXT = new ThreadLocal<>();

    private OperatorContextHolder() {
        throw new IllegalStateException("Utility class");
    }

    /**
     * 绑定操作人上下文。
     *
     * @param operatorContext 操作人上下文
     */
    public static void set(OperatorContext operatorContext) {
        CONTEXT.set(operatorContext);
    }

    /**
     * 获取当前请求的操作人上下文。
     *
     * @return 未绑定时返回 {@code null}
     */
    public static OperatorContext current() {
        return CONTEXT.get();
    }

    /**
     * 清理上下文。
     */
    public static void clear() {
        CONTEXT.remove();
    }
}
