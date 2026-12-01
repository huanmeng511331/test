package com.dtazziboot.todo.support.identity;

/**
 * 请求级身份上下文持有器，由拦截器写入、请求结束后清理
 *
 * @author AiWork
 * @date 2026/12/01
 */
public final class IdentityContextHolder {

    private static final ThreadLocal<UserContext> CONTEXT = new ThreadLocal<>();

    private IdentityContextHolder() {
        throw new IllegalStateException("Utility class");
    }

    /**
     * 写入当前请求的身份
     *
     * @param userContext 用户上下文
     */
    public static void set(UserContext userContext) {
        CONTEXT.set(userContext);
    }

    /**
     * 获取当前请求的身份
     *
     * @return 用户上下文，未写入时为 null
     */
    public static UserContext get() {
        return CONTEXT.get();
    }

    /**
     * 清理当前请求的身份，避免线程复用串号
     */
    public static void clear() {
        CONTEXT.remove();
    }
}
