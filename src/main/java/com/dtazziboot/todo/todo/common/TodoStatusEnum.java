package com.dtazziboot.todo.todo.common;

/**
 * 待办事项状态
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum TodoStatusEnum {

    /** 待处理（本期唯一可写入值） */
    PENDING(1, "待处理"),

    /** 已完成（预留） */
    COMPLETED(2, "已完成"),

    /** 已取消（预留） */
    CANCELLED(3, "已取消");

    /**
     * 状态码
     */
    private final int code;

    /**
     * 状态描述
     */
    private final String description;

    TodoStatusEnum(int code, String description) {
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
