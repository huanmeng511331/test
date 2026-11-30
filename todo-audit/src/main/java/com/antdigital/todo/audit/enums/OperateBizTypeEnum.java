package com.antdigital.todo.audit.enums;

/**
 * 业务类型枚举（操作日志的 {@code biz_type} 取值）。
 */
public enum OperateBizTypeEnum {

    /** 待办事项。 */
    TODO_TASK("TODO_TASK", "待办事项");

    private final String code;

    private final String desc;

    OperateBizTypeEnum(String code, String desc) {
        this.code = code;
        this.desc = desc;
    }

    public String getCode() {
        return code;
    }

    public String getDesc() {
        return desc;
    }
}
