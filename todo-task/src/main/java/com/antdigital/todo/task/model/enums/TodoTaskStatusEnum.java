package com.antdigital.todo.task.model.enums;

/**
 * 待办状态枚举，对应 {@code biz_todo_task.status}。
 *
 * <p>本期仅创建，只有 {@link #PENDING} 可达；其余为后续编辑/流转预留。</p>
 */
public enum TodoTaskStatusEnum {

    /** 待处理（本期唯一可达状态）。 */
    PENDING(0, "待处理"),

    /** 已完成（本期不可达）。 */
    DONE(1, "已完成"),

    /** 已取消（本期不可达）。 */
    CANCELED(2, "已取消");

    private final int code;

    private final String desc;

    TodoTaskStatusEnum(int code, String desc) {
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
