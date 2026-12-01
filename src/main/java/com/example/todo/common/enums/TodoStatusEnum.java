package com.example.todo.common.enums;

/**
 * 待办事项状态枚举
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum TodoStatusEnum {

    /** 未完成 */
    PENDING("PENDING", "未完成"),

    /** 已完成（预留，本次不涉及） */
    DONE("DONE", "已完成");

    private final String code;
    private final String desc;

    TodoStatusEnum(String code, String desc) {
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
