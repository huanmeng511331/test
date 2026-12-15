package com.dtazziboot.todo.auth;

import com.dtazziboot.todo.common.ResultCode;
import com.dtazziboot.todo.exception.BizException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.web.servlet.HandlerInterceptor;

/**
 * 登录态拦截器：校验全局统一登录体系写入的请求头身份，写入上下文。
 *
 * <p>约定请求头 {@code X-Tenant-Id} 与 {@code X-User-Id} 由网关统一鉴权后透传，本服务不再信任请求体中的归属字段。</p>
 */
public class LoginInterceptor implements HandlerInterceptor {

    private static final String HEADER_TENANT_ID = "X-Tenant-Id";
    private static final String HEADER_USER_ID = "X-User-Id";

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        String tenantId = request.getHeader(HEADER_TENANT_ID);
        String userId = request.getHeader(HEADER_USER_ID);
        if (isBlank(tenantId) || isBlank(userId)) {
            throw new BizException(ResultCode.UNAUTHORIZED);
        }
        LoginUserContext.set(new LoginUser(tenantId.trim(), userId.trim()));
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response,
                                Object handler, Exception ex) {
        LoginUserContext.clear();
    }

    private boolean isBlank(String value) {
        return value == null || value.trim().isEmpty();
    }
}
