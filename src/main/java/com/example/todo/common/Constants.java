package com.example.todo.common;

import java.time.ZoneId;

/**
 * 通用常量。
 */
public final class Constants {

    public static final String RESULT_OK = "OK";
    public static final String RESULT_FAIL = "FAIL";
    public static final int STATUS_TODO = 0;
    public static final int NOT_DELETED = 0;
    public static final int TITLE_MAX_LENGTH = 100;
    public static final int DESCRIPTION_MAX_LENGTH = 1000;
    public static final int IDEM_KEY_MAX_LENGTH = 64;
    public static final String DATE_TIME_PATTERN = "yyyy-MM-dd HH:mm:ss";
    public static final ZoneId ZONE_ASIA_SHANGHAI = ZoneId.of("Asia/Shanghai");
    public static final String MDC_TRACE_ID = "traceId";
    public static final String HEADER_TRACE_ID = "X-Trace-Id";

    private Constants() {
    }
}
