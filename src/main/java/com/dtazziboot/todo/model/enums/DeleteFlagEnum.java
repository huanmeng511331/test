package com.dtazziboot.todo.model.enums;

/**
 * 逻辑删除标识：0=未删除，1=已删除。
 */
public enum DeleteFlagEnum {

    /** 未删除。 */
    NOT_DELETED(0),
    /** 已删除（预留）。 */
    DELETED(1);

    private final Integer code;

    DeleteFlagEnum(Integer code) {
        this.code = code;
    }

    public Integer getCode() {
        return code;
    }
}
