package com.dtazziboot.todo.model.enums;

/**
 * 事项状态枚举：0=待处理（创建默认值）。
 */
public enum TodoStatusEnum {

    /** 待处理。 */
    PENDING(0, "待处理");

    private final Integer code;
    private final String desc;

    TodoStatusEnum(Integer code, String desc) {
        this.code = code;
        this.desc = desc;
    }

    public Integer getCode() {
        return code;
    }

    public String getDesc() {
        return desc;
    }
}
