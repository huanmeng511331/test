package com.dtazziboot.todo.todo.common;

/**
 * 待办事项优先级
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum TodoPriorityEnum {

    /** 高（预留） */
    HIGH(1, "高"),

    /** 中（本期默认） */
    MEDIUM(2, "中"),

    /** 低（预留） */
    LOW(3, "低");

    /**
     * 优先级码
     */
    private final int code;

    /**
     * 优先级描述
     */
    private final String description;

    TodoPriorityEnum(int code, String description) {
        this.code = code;
        this.description = description;
    }

    public int getCode() {
        return code;
    }

    public String getDescription() {
        return description;
    }

    /**
     * 判断编码是否为合法优先级
     *
     * @param code 优先级编码
     * @return true 表示合法
     */
    public static boolean isValid(int code) {
        for (TodoPriorityEnum value : values()) {
            if (value.code == code) {
                return true;
            }
        }
        return false;
    }
}
