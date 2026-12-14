package com.dtazziboot.todo.common.constant;

/**
 * 待办模块常量（与系分 5.2.1.3 保持一致）
 *
 * @author AiWork
 * @date 2026/12/14
 */
public final class TodoConst {

    /**
     * 事项名称最大字符数
     */
    public static final int TITLE_MAX_LEN = 128;

    /**
     * 事项描述最大字符数
     */
    public static final int DESC_MAX_LEN = 1024;

    /**
     * 幂等键最大长度
     */
    public static final int REQUEST_ID_MAX_LEN = 64;

    /**
     * 新建待办初始状态
     */
    public static final int DEFAULT_STATUS = 0;

    /**
     * 新建待办初始版本号
     */
    public static final int DEFAULT_VERSION = 0;

    /**
     * 默认租户 ID（单租户部署时为固定值）
     */
    public static final Long DEFAULT_TENANT_ID = 1L;

    /**
     * 日志中描述字段截断长度
     */
    public static final int LOG_DESC_MAX_LEN = 50;

    /**
     * 应急开关配置项
     */
    public static final String CREATE_ENABLED_KEY = "todo.create.enabled";

    private TodoConst() {
        throw new IllegalStateException("常量类不允许实例化");
    }
}
