package com.dtazziboot.base.common.web;

/**
 * 登录用户 ThreadLocal 上下文：由 LoginStateInterceptor 写入并在请求结束清理；
 * 归属字段（租户/创建人）一律从此处获取，不信任前端传入（系分 R03）
 *
 * @author AiWork
 * @date 2026/12/01
 */
public final class UserContextHolder {

    private static final ThreadLocal<LoginUser> CONTEXT = new ThreadLocal<>();

    private UserContextHolder() {
    }

    /**
     * 写入当前登录用户
     *
     * @param loginUser 登录用户
     */
    public static void set(LoginUser loginUser) {
        CONTEXT.set(loginUser);
    }

    /**
     * 读取当前登录用户
     *
     * @return 登录用户，登录态缺失时返回 null（由业务侧决定如何处理）
     */
    public static LoginUser getUser() {
        return CONTEXT.get();
    }

    /**
     * 清理上下文，防止线程复用串号
     */
    public static void clear() {
        CONTEXT.remove();
    }
}
