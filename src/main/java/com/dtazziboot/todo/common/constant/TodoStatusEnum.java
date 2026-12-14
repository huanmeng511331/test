package com.dtazziboot.todo.common.constant;

/**
 * 待办状态枚举（取值已固定，避免后续枚举漂移与数据迁移）
 *
 * @author AiWork
 * @date 2026/12/14
 */
public enum TodoStatusEnum {
    /** 待办中（创建后初始态） */
    PENDING(0, "待办中"),

    /** 已完成（本期不可达，后续版本） */
    DONE(1, "已完成"),

    /** 已取消（本期不可达，后续版本） */
    CANCELLED(2, "已取消");

    /**
     * 状态码
     */
    private final int code;

    /**
     * 状态描述
     */
    private final String desc;

    TodoStatusEnum(int code, String desc) {
        this.code = code;
        this.desc = desc;
    }

    /**
     * 获取状态码
     *
     * @return 状态码
     */
    public int getCode() {
        return code;
    }

    /**
     * 获取状态描述
     *
     * @return 状态描述
     */
    public String getDesc() {
        return desc;
    }

    /**
     * 根据状态码匹配枚举
     *
     * @param code 状态码
     * @return 匹配的枚举，未匹配返回 null
     */
    public static TodoStatusEnum of(Integer code) {
        if (code == null) {
            return null;
        }
        for (TodoStatusEnum statusEnum : values()) {
            if (statusEnum.code == code) {
                return statusEnum;
            }
        }
        return null;
    }
}
