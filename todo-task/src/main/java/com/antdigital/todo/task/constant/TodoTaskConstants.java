package com.antdigital.todo.task.constant;

/**
 * 待办事项模块常量。
 */
public final class TodoTaskConstants {

    /** 事项名称最大字符数（按 Unicode 码点计）。 */
    public static final int TASK_NAME_MAX_LENGTH = 128;

    /** 事项描述最大字符数（按 Unicode 码点计）。 */
    public static final int TASK_DESC_MAX_LENGTH = 1024;

    /** 未删除标记。 */
    public static final int NOT_DELETED = 0;

    /** 限流计数键前缀。 */
    public static final String RATE_LIMIT_KEY_PREFIX = "todo:task:create";

    /** 出参时间格式。 */
    public static final String DATE_TIME_PATTERN = "yyyy-MM-dd HH:mm:ss";

    private TodoTaskConstants() {
        throw new IllegalStateException("Utility class");
    }
}
