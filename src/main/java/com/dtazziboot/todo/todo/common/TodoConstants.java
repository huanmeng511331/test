package com.dtazziboot.todo.todo.common;

/**
 * 待办事项模块常量
 *
 * @author AiWork
 * @date 2026/12/01
 */
public final class TodoConstants {

    private TodoConstants() {
        throw new IllegalStateException("Utility class");
    }

    /**
     * 事项名称最大字符数
     */
    public static final int TITLE_MAX_LEN = 100;

    /**
     * 事项描述最大字符数
     */
    public static final int CONTENT_MAX_LEN = 1000;

    /**
     * 幂等键最大长度
     */
    public static final int REQUEST_ID_MAX_LEN = 64;

    /**
     * 事项名称列宽（title VARCHAR(200)，按 utf8mb4 字符计）
     */
    public static final int TITLE_COLUMN_MAX_LEN = 200;

    /**
     * 事项描述列宽（content VARCHAR(4000)，按 utf8mb4 字符计）
     */
    public static final int CONTENT_COLUMN_MAX_LEN = 4000;

    /**
     * 创建入口开关配置键
     */
    public static final String CREATE_ENABLED_KEY = "todo.create.enabled";

    /**
     * 幂等业务类型：创建待办
     */
    public static final String BIZ_TYPE_TODO_CREATE = "TODO_CREATE";

    /**
     * 幂等键合法字符正则：字母、数字、下划线、短横线
     */
    public static final String REQUEST_ID_PATTERN = "^[A-Za-z0-9_-]+$";

    /**
     * 时间格式
     */
    public static final String DATE_TIME_PATTERN = "yyyy-MM-dd HH:mm:ss";

    /**
     * 时间所在时区
     */
    public static final String ZONE_GMT8 = "GMT+8";
}
