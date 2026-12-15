package com.example.todo.common;

import java.io.IOException;
import java.nio.charset.StandardCharsets;

import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;
import org.springframework.web.servlet.HandlerInterceptor;

/**
 * 全局登录态拦截器：校验网关注入的身份签名并注入租户/用户上下文。
 *
 * <p>身份请求头须携带网关 HMAC-SHA256 签名（X-Auth-Signature）、时间戳（X-Auth-Timestamp）
 * 与随机数（X-Auth-Nonce），防止客户端直接伪造 X-Tenant-Id / X-Owner-Id。
 */
@Component
public class AuthInterceptor implements HandlerInterceptor {

    private static final Logger LOGGER = LoggerFactory.getLogger(AuthInterceptor.class);

    private static final String HEADER_TENANT_ID = "X-Tenant-Id";
    private static final String HEADER_OWNER_ID = "X-Owner-Id";
    private static final String HEADER_TIMESTAMP = "X-Auth-Timestamp";
    private static final String HEADER_NONCE = "X-Auth-Nonce";
    private static final String HEADER_SIGNATURE = "X-Auth-Signature";

    private final ObjectMapper objectMapper;
    private final AuthSignatureVerifier signatureVerifier;

    public AuthInterceptor(ObjectMapper objectMapper, AuthSignatureVerifier signatureVerifier) {
        this.objectMapper = objectMapper;
        this.signatureVerifier = signatureVerifier;
    }

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler)
            throws IOException {
        Long tenantId = parseLong(request.getHeader(HEADER_TENANT_ID));
        Long ownerId = parseLong(request.getHeader(HEADER_OWNER_ID));
        boolean verified = signatureVerifier.verify(tenantId, ownerId,
                request.getHeader(HEADER_TIMESTAMP), request.getHeader(HEADER_NONCE),
                request.getHeader(HEADER_SIGNATURE));
        if (!verified) {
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
            LOGGER.warn("身份请求头格式非法, value={}", value);
            return null;
        }
    }
}
