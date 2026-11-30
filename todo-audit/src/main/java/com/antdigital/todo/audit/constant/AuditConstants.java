package com.antdigital.todo.audit.constant;

/**
 * 审计模块常量。
 */
public final class AuditConstants {

    /** {@code detail} 字段最大字符数。 */
    public static final int DETAIL_MAX_LENGTH = 2048;

    /** 应用日志中事项名称的最大打印字符数（脱敏展示）。 */
    public static final int DETAIL_PREVIEW_LENGTH = 64;

    /** 审计数据保留天数下限。 */
    public static final int AUDIT_RETENTION_DAYS = 180;

    /** 摘要超长时的省略标记。 */
    public static final String TRUNCATED_SUFFIX = "…";

    /** 未删除标记。 */
    public static final int NOT_DELETED = 0;

    private AuditConstants() {
        throw new IllegalStateException("Utility class");
    }
}
