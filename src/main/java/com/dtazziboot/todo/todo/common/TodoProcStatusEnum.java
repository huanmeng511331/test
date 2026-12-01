package com.dtazziboot.todo.todo.common;

/**
 * 创建请求幂等记录处理状态
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum TodoProcStatusEnum {

    /** 处理中 */
    PROCESSING(1, "处理中"),

    /** 成功 */
    SUCCESS(2, "成功"),

    /** 失败 */
    FAILED(3, "失败");

    /**
     * 状态码
     */
    private final int code;

    /**
     * 状态描述
     */
    private final String description;

    TodoProcStatusEnum(int code, String description) {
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
