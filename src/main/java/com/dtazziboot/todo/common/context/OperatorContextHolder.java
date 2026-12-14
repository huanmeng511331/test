package com.dtazziboot.todo.common.context;

/**
 * 操作人上下文持有者：基于 ThreadLocal，请求结束必须清理避免线程复用串号
 *
 * @author AiWork
 * @date 2026/12/14
 */
public final class OperatorContextHolder {

    private static final ThreadLocal<OperatorContext> CONTEXT = new ThreadLocal<>();

    private OperatorContextHolder() {
        throw new IllegalStateException("工具类不允许实例化");
    }

    /**
     * 设置当前线程上下文
     *
     * @param context 操作人上下文
     */
    public static void set(OperatorContext context) {
        CONTEXT.set(context);
    }

    /**
     * 获取当前线程上下文
     *
     * @return 操作人上下文，未设置返回 null
     */
    public static OperatorContext get() {
        return CONTEXT.get();
    }

    /**
     * 清理当前线程上下文
     */
    public static void clear() {
        CONTEXT.remove();
    }
}
