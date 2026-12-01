package com.dtazziboot.todo.support.util;

import java.time.LocalDateTime;
import java.time.ZoneId;

/**
 * 时间工具：统一业务时区，避免依赖 JVM 默认时区
 *
 * @author AiWork
 * @date 2026/12/01
 */
public final class DateTimeSupport {

    /**
     * 业务时区标识（东八区）
     */
    public static final String ZONE_GMT8 = "GMT+8";

    /**
     * 业务时区
     */
    public static final ZoneId BUSINESS_ZONE = ZoneId.of(ZONE_GMT8);

    private DateTimeSupport() {
        throw new IllegalStateException("Utility class");
    }

    /**
     * 获取业务时区下的当前时间，落库统一使用
     *
     * @return 业务时区当前时间
     */
    public static LocalDateTime nowInBusinessZone() {
        return LocalDateTime.now(BUSINESS_ZONE);
    }
}
