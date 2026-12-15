package com.example.todo.common;

import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.time.Instant;
import java.util.HexFormat;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;

/**
 * 网关注入身份请求头的签名校验器。
 *
 * <p>签名算法：HMAC-SHA256(secret, tenantId|ownerId|timestamp|nonce)，十六进制小写。
 */
@Component
public class AuthSignatureVerifier {

    private static final Logger LOGGER = LoggerFactory.getLogger(AuthSignatureVerifier.class);

    private static final String HMAC_ALGORITHM = "HmacSHA256";

    private final TodoProperties todoProperties;
    private final Map<String, Long> nonceExpirations = new ConcurrentHashMap<>();

    public AuthSignatureVerifier(TodoProperties todoProperties) {
        this.todoProperties = todoProperties;
    }

    /**
     * 校验身份请求头签名。
     *
     * @return 校验通过返回 true
     */
    public boolean verify(Long tenantId, Long ownerId, String timestamp, String nonce, String signature) {
        TodoProperties.Auth auth = todoProperties.getAuth();
        String secret = auth.getSignSecret();
        if (!StringUtils.hasText(secret)) {
            LOGGER.warn("登录态签名密钥未配置，拒绝请求");
            return false;
        }
        if (tenantId == null || ownerId == null || !StringUtils.hasText(timestamp)
                || !StringUtils.hasText(nonce) || !StringUtils.hasText(signature)) {
            return false;
        }
        long timestampSeconds = parseTimestamp(timestamp.trim());
        if (timestampSeconds < 0) {
            return false;
        }
        long nowSeconds = Instant.now().getEpochSecond();
        if (Math.abs(nowSeconds - timestampSeconds) > auth.getMaxClockSkewSeconds()) {
            LOGGER.warn("签名时间戳超出允许范围, timestamp={}", timestamp);
            return false;
        }
        String trimmedNonce = nonce.trim();
        String expected = sign(secret, tenantId, ownerId, timestamp.trim(), trimmedNonce);
        if (expected == null) {
            return false;
        }
        byte[] expectedBytes = expected.getBytes(StandardCharsets.UTF_8);
        byte[] actualBytes = signature.trim().getBytes(StandardCharsets.UTF_8);
        if (!MessageDigest.isEqual(expectedBytes, actualBytes)) {
            LOGGER.warn("登录态签名校验失败, tenantId={}, ownerId={}", tenantId, ownerId);
            return false;
        }
        if (!markNonce(trimmedNonce, nowSeconds, auth)) {
            LOGGER.warn("签名随机数重复使用, nonce={}", trimmedNonce);
            return false;
        }
        return true;
    }

    private long parseTimestamp(String value) {
        try {
            return Long.parseLong(value);
        } catch (NumberFormatException ex) {
            LOGGER.warn("签名时间戳格式非法, timestamp={}", value);
            return -1L;
        }
    }

    private boolean markNonce(String nonce, long nowSeconds, TodoProperties.Auth auth) {
        if (nonceExpirations.size() > auth.getNonceCacheSize()) {
            nonceExpirations.entrySet().removeIf(entry -> entry.getValue() < nowSeconds);
        }
        long expiry = nowSeconds + auth.getMaxClockSkewSeconds();
        return nonceExpirations.putIfAbsent(nonce, expiry) == null;
    }

    private String sign(String secret, Long tenantId, Long ownerId, String timestamp, String nonce) {
        String payload = tenantId + "|" + ownerId + "|" + timestamp + "|" + nonce;
        try {
            Mac mac = Mac.getInstance(HMAC_ALGORITHM);
            mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), HMAC_ALGORITHM));
            return HexFormat.of().formatHex(mac.doFinal(payload.getBytes(StandardCharsets.UTF_8)));
        } catch (GeneralSecurityException ex) {
            LOGGER.error("登录态签名计算失败", ex);
            return null;
        }
    }
}
