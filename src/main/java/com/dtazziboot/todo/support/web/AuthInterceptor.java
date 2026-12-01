package com.dtazziboot.todo.support.web;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.IdentityContextHolder;
import com.dtazziboot.todo.support.identity.UserContext;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;
import org.springframework.web.servlet.HandlerInterceptor;

/**
 * 登录态拦截器：校验网关注入的身份头，写入请求级身份上下文
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Component
public class AuthInterceptor implements HandlerInterceptor {

    /**
     * 用户标识请求头
     */
    public static final String HEADER_USER_ID = "x-user-id";

    /**
     * 租户标识请求头
     */
    public static final String HEADER_TENANT_ID = "x-tenant-id";

    /**
     * 默认租户标识（单租户部署，网关未下发行时使用）
     */
    public static final long DEFAULT_TENANT_ID = 0L;

    private static final Logger logger = LoggerFactory.getLogger(AuthInterceptor.class);

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        String userId = request.getHeader(HEADER_USER_ID);
        if (!StringUtils.hasText(userId)) {
            throw new BusinessException(ErrorCode.COMMON_NOT_LOGIN);
        }
        String tenantHeader = request.getHeader(HEADER_TENANT_ID);
        long tenantId = parseTenantId(tenantHeader);
        IdentityContextHolder.set(new UserContext(userId.trim(), tenantId));
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response,
                                Object handler, Exception ex) {
        IdentityContextHolder.clear();
    }

    /**
     * 解析租户标识：身份头缺失时按单租户部署回落默认租户，非法值一律拒绝
     *
     * @param tenantHeader 租户请求头
     * @return 租户标识
     */
    private long parseTenantId(String tenantHeader) {
        if (!StringUtils.hasText(tenantHeader)) {
            return DEFAULT_TENANT_ID;
        }
        String trimmed = tenantHeader.trim();
        try {
            long tenantId = Long.parseLong(trimmed);
            if (tenantId < 0) {
                throw new NumberFormatException("negative tenant id");
            }
            return tenantId;
        } catch (NumberFormatException e) {
            logger.warn("tenant header invalid, request rejected. tenantHeader={}", trimmed);
            throw new BusinessException(ErrorCode.COMMON_IDENTITY_MISSING);
        }
    }
}
