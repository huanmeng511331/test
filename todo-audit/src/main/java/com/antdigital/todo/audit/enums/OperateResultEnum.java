package com.antdigital.todo.audit.enums;

/**
 * 操作结果枚举（操作日志的 {@code operate_result} 取值）。
 */
public enum OperateResultEnum {

    /** 成功。 */
    SUCCESS(1, "成功"),

    /** 失败。 */
    FAILURE(0, "失败");

    private final int code;

    private final String desc;

    OperateResultEnum(int code, String desc) {
        this.code = code;
        this.desc = desc;
    }

    public int getCode() {
        return code;
    }

    public String getDesc() {
        return desc;
    }
}
