package com.example.todo.common.context;

/**
 * 登录上下文持有器，基于 ThreadLocal 实现线程级隔离
 *
 * @author AiWork
 * @date 2026/12/01
 */
public final class LoginContextHolder {

    private static final ThreadLocal<LoginContext> HOLDER = new ThreadLocal<>();

    private LoginContextHolder() {
    }

    /**
     * 设置当前线程登录上下文
     *
     * @param context 登录上下文
     */
    public static void set(LoginContext context) {
        HOLDER.set(context);
    }

    /**
     * 获取当前线程登录上下文
     *
     * @return 登录上下文，可能为 null
     */
    public static LoginContext get() {
        return HOLDER.get();
    }

    /**
     * 清理当前线程登录上下文
     */
    public static void clear() {
        HOLDER.remove();
    }
}
