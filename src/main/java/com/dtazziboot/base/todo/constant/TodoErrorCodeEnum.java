package com.dtazziboot.base.todo.constant;

import com.dtazziboot.base.common.exception.ErrorCode;

/**
 * 待办模块错误码（模块码 TODO，格式 {MODULE}_{SEQ}，见系分 5.1.2）
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum TodoErrorCodeEnum implements ErrorCode {

    /**
     * 事项名称不能为空
     */
    NAME_REQUIRED("TODO_001", "事项名称不能为空"),

    /**
     * 事项名称超长（trim 后 >64 字符）
     */
    NAME_TOO_LONG("TODO_002", "事项名称最多64个字符"),

    /**
     * 事项描述超长（trim 后 >512 字符，明确反馈优于静默截断）
     */
    DESCRIPTION_TOO_LONG("TODO_003", "事项描述最多512个字符"),

    /**
     * 登录态缺失或无效
     */
    LOGIN_REQUIRED("TODO_004", "登录态缺失或无效，请重新登录"),

    /**
     * 功能未开放（应急开关关闭，系分 7.3 可应急：不报系统错误）
     */
    CREATE_DISABLED("TODO_005", "功能未开放，请稍后重试"),

    /**
     * 系统内部错误（含存储层异常）
     */
    SYSTEM_ERROR("TODO_999", "系统内部错误，请稍后重试");

    private final String code;

    private final String message;

    TodoErrorCodeEnum(String code, String message) {
        this.code = code;
        this.message = message;
    }

    @Override
    public String getCode() {
        return code;
    }

    @Override
    public String getMessage() {
        return message;
    }
}
