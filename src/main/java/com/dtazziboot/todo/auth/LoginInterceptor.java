package com.dtazziboot.todo.auth;

import com.dtazziboot.todo.common.ResultCode;
import com.dtazziboot.todo.config.TodoProperties;
import com.dtazziboot.todo.exception.BizException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.web.servlet.HandlerInterceptor;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.HexFormat;

/**
 * 登录态拦截器：校验全局统一登录体系写入的请求头身份，写入上下文。
 *
 * <p>约定请求头 {@code X-Tenant-Id} 与 {@code X-User-Id} 由网关统一鉴权后透传，
 * 并携带网关签名头 {@code X-Gateway-Signature}（HMAC-SHA256）；
 * 本服务校验签名后再信任身份，避免绕过网关伪造请求头。</p>
 */
public class LoginInterceptor implements HandlerInterceptor {

    private static final Logger logger = LoggerFactory.getLogger(LoginInterceptor.class);

    private static final String HEADER_TENANT_ID = "X-Tenant-Id";
    private static final String HEADER_USER_ID = "X-User-Id";
    private static final String HEADER_GATEWAY_SIGNATURE = "X-Gateway-Signature";
    private static final String HMAC_ALGORITHM = "HmacSHA256";

    private final TodoProperties todoProperties;

    public LoginInterceptor(TodoProperties todoProperties) {
        this.todoProperties = todoProperties;
    }

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        String tenantId = request.getHeader(HEADER_TENANT_ID);
        String userId = request.getHeader(HEADER_USER_ID);
        if (isBlank(tenantId) || isBlank(userId)) {
            throw new BizException(ResultCode.UNAUTHORIZED);
        }
        String trimmedTenantId = tenantId.trim();
        String trimmedUserId = userId.trim();
        String signature = request.getHeader(HEADER_GATEWAY_SIGNATURE);
        if (!verifyGatewaySignature(trimmedTenantId, trimmedUserId, signature)) {
            logger.warn("网关签名校验失败, tenantId={}, creatorId={}", trimmedTenantId, trimmedUserId);
            throw new BizException(ResultCode.UNAUTHORIZED);
        }
        LoginUserContext.set(new LoginUser(trimmedTenantId, trimmedUserId));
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

    private boolean verifyGatewaySignature(String tenantId, String userId, String signature) {
        String secret = todoProperties.getGatewaySignatureSecret();
        if (isBlank(secret) || isBlank(signature)) {
            return false;
        }
        try {
            Mac mac = Mac.getInstance(HMAC_ALGORITHM);
            mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), HMAC_ALGORITHM));
            byte[] expected = mac.doFinal((tenantId + "|" + userId).getBytes(StandardCharsets.UTF_8));
            byte[] actual = HexFormat.of().parseHex(signature.trim());
            return MessageDigest.isEqual(expected, actual);
        } catch (Exception ex) { logger.warn("网关签名计算异常, msg={}", ex.getMessage()); return false; }
    }
}
