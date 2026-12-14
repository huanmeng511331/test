package com.dtazziboot.todo.common.constant;

/**
 * 软删除标识枚举
 *
 * @author AiWork
 * @date 2026/12/14
 */
public enum DeletedEnum {
    /** 未删除 */
    NOT_DELETED(0, "未删除"),

    /** 已删除 */
    DELETED(1, "已删除");

    /**
     * 标识值
     */
    private final int code;

    /**
     * 描述
     */
    private final String desc;

    DeletedEnum(int code, String desc) {
        this.code = code;
        this.desc = desc;
    }

    /**
     * 获取标识值
     *
     * @return 标识值
     */
    public int getCode() {
        return code;
    }

    /**
     * 获取描述
     *
     * @return 描述
     */
    public String getDesc() {
        return desc;
    }
}
