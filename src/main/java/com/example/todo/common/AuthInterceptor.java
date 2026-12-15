package com.example.todo.common;

import java.io.IOException;
import java.nio.charset.StandardCharsets;

import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;
import org.springframework.web.servlet.HandlerInterceptor;

/**
 * 全局登录态拦截器：解析内部统一登录态并注入租户/用户上下文。
 * 示例实现从网关注入的请求头 X-Tenant-Id、X-Owner-Id 读取，实际接入内部 SSO 时替换解析逻辑。
 */
@Component
public class AuthInterceptor implements HandlerInterceptor {

    private static final String HEADER_TENANT_ID = "X-Tenant-Id";
    private static final String HEADER_OWNER_ID = "X-Owner-Id";

    private final ObjectMapper objectMapper;

    public AuthInterceptor(ObjectMapper objectMapper) {
        this.objectMapper = objectMapper;
    }

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler)
            throws IOException {
        String tenantHeader = request.getHeader(HEADER_TENANT_ID);
        String ownerHeader = request.getHeader(HEADER_OWNER_ID);
        Long tenantId = parseLong(tenantHeader);
        Long ownerId = parseLong(ownerHeader);
        if (tenantId == null || ownerId == null) {
            response.setStatus(HttpStatus.UNAUTHORIZED.value());
            response.setContentType(MediaType.APPLICATION_JSON_VALUE);
            response.setCharacterEncoding(StandardCharsets.UTF_8.name());
            response.getWriter().write(objectMapper.writeValueAsString(ApiResponse.fail(ErrorCode.COMMON_001)));
            return false;
        }
        UserContextHolder.set(new UserContext(tenantId, ownerId));
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response, Object handler,
                                Exception ex) {
        UserContextHolder.clear();
    }

    private Long parseLong(String value) {
        if (!StringUtils.hasText(value)) {
            return null;
        }
        try {
            return Long.valueOf(value.trim());
        } catch (NumberFormatException ex) {
            return null;
        }
    }
}
