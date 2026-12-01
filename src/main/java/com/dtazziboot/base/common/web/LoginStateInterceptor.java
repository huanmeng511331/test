package com.dtazziboot.base.common.web;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.stereotype.Component;
import org.springframework.web.servlet.HandlerInterceptor;

/**
 * 登录态拦截器：从 oneapi 网关注入的请求头解析登录用户并写入上下文；
 * /api/** 全部拦截，无白名单（系分 6.4.2.3）。登录态是否缺失由业务层强制校验（TODO_004）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Component
public class LoginStateInterceptor implements HandlerInterceptor {

    /**
     * 网关注入的租户ID请求头
     */
    public static final String HEADER_TENANT_ID = "X-Tenant-Id";

    /**
     * 网关注入的用户ID请求头
     */
    public static final String HEADER_USER_ID = "X-User-Id";

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        Long tenantId = parseLong(request.getHeader(HEADER_TENANT_ID));
        Long userId = parseLong(request.getHeader(HEADER_USER_ID));
        if (tenantId != null && userId != null) {
            UserContextHolder.set(new LoginUser(tenantId, userId));
        }
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response, Object handler,
            Exception ex) {
        UserContextHolder.clear();
    }

    /**
     * 宽松解析请求头数字：非法值视为未注入，交由业务层登录态校验兜底
     */
    private Long parseLong(String raw) {
        if (raw == null || raw.isBlank()) {
            return null;
        }
        try {
            return Long.valueOf(raw.trim());
        } catch (NumberFormatException e) {
            return null;
        }
    }
}
