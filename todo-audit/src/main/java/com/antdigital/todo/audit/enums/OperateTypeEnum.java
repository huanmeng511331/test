package com.antdigital.todo.audit.enums;

/**
 * 操作类型枚举（操作日志的 {@code operate_type} 取值）。
 */
public enum OperateTypeEnum {

    /** 创建。 */
    CREATE("CREATE", "创建");

    private final String code;

    private final String desc;

    OperateTypeEnum(String code, String desc) {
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
