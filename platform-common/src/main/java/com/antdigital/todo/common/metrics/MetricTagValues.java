package com.antdigital.todo.common.metrics;

import org.springframework.util.StringUtils;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;

/**
 * 埋点标签值处理工具。
 *
 * <p>监控维度中的用户标识必须脱敏：这里对原始 ID 做 SHA-256 后截断为 16 位十六进制串，
 * 既可区分不同用户，又不可还原为原始 ID。</p>
 */
public final class MetricTagValues {

    /** 脱敏串长度（十六进制字符数）。 */
    public static final int MASKED_LENGTH = 16;

    /** 哈希算法不可用时的兜底标签值（埋点不得影响主流程）。 */
    public static final String MASKED_UNAVAILABLE = "unavailable";

    private static final char[] HEX_DIGITS = "0123456789abcdef".toCharArray();

    /**
     * 对标识做不可逆脱敏。
     *
     * @param identifier 原始标识，可为空
     * @return 16 位十六进制串；入参为空时返回空串
     */
    public static String maskIdentifier(String identifier) {
        if (!StringUtils.hasText(identifier)) {
            return "";
        }
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            byte[] hash = digest.digest(identifier.getBytes(StandardCharsets.UTF_8));
            char[] masked = new char[MASKED_LENGTH];
            for (int index = 0; index < MASKED_LENGTH / 2; index++) {
                int current = hash[index] & 0xFF;
                masked[index * 2] = HEX_DIGITS[current >>> 4];
                masked[index * 2 + 1] = HEX_DIGITS[current & 0x0F];
            }
            return new String(masked);
        } catch (NoSuchAlgorithmException exception) {
            return MASKED_UNAVAILABLE;
        }
    }

    private MetricTagValues() {
        throw new IllegalStateException("Utility class");
    }
}
