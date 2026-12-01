package com.example.todo.common.interceptor;

import com.example.todo.common.constant.TodoErrorCode;
import com.example.todo.common.context.LoginContext;
import com.example.todo.common.context.LoginContextHolder;
import com.example.todo.common.exception.BusinessException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.web.servlet.HandlerInterceptor;

/**
 * 登录上下文拦截器，将统一认证网关注入的租户/用户信息写入 ThreadLocal 登录上下文
 *
 * <p>登录态校验由统一认证网关完成，本拦截器仅从可信请求头读取身份信息并注入登录上下文；
 * 缺少身份信息时拒绝请求（TODO_005），并在请求完成后清理上下文。</p>
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class LoginContextInterceptor implements HandlerInterceptor {

    /** 租户ID请求头 */
    private static final String HEADER_TENANT_ID = "X-Tenant-Id";

    /** 用户ID请求头 */
    private static final String HEADER_USER_ID = "X-User-Id";

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        String tenantId = trimToNull(request.getHeader(HEADER_TENANT_ID));
        String userId = trimToNull(request.getHeader(HEADER_USER_ID));
        if (tenantId == null || userId == null) {
            throw new BusinessException(TodoErrorCode.NOT_LOGIN);
        }

        LoginContext loginContext = new LoginContext();
        loginContext.setTenantId(tenantId);
        loginContext.setUserId(userId);
        LoginContextHolder.set(loginContext);
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response, Object handler,
            Exception ex) {
        LoginContextHolder.clear();
    }

    /**
     * 去除字符串首尾空格，全空白返回 null
     *
     * @param value 原始值
     * @return 归一化后的值，可能为 null
     */
    private String trimToNull(String value) {
        if (value == null) {
            return null;
        }
        String trimmed = value.trim();
        return trimmed.isEmpty() ? null : trimmed;
    }
}
