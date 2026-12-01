package com.dtazziboot.todo.todo.common;

/**
 * 待办事项逻辑删除标识
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum TodoDeletedEnum {

    /** 未删除 */
    NOT_DELETED(0, "未删除"),

    /** 已删除 */
    DELETED(1, "已删除");

    /**
     * 删除标识码
     */
    private final int code;

    /**
     * 标识描述
     */
    private final String description;

    TodoDeletedEnum(int code, String description) {
        this.code = code;
        this.description = description;
    }

    public int getCode() {
        return code;
    }

    public String getDescription() {
        return description;
    }
}
