package com.example.todo.common.constant;

/**
 * 待办事项错误码枚举
 *
 * <p>错误码格式遵循 {MODULE}_{SEQ}，模块码为 TODO，成功码为 SUCCESS。</p>
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum TodoErrorCode {

    /** 成功 */
    SUCCESS("SUCCESS", "成功"),

    /** 事项名称不能为空 */
    TITLE_EMPTY("TODO_001", "事项名称不能为空"),

    /** 事项名称长度超限 */
    TITLE_TOO_LONG("TODO_002", "事项名称长度超限"),

    /** 事项描述长度超限 */
    DESCRIPTION_TOO_LONG("TODO_003", "事项描述长度超限"),

    /** 系统内部异常 */
    SYSTEM_ERROR("TODO_004", "系统内部异常"),

    /** 未登录或登录态失效 */
    NOT_LOGIN("TODO_005", "未登录或登录态失效");

    private final String code;
    private final String message;

    TodoErrorCode(String code, String message) {
        this.code = code;
        this.message = message;
    }

    public String getCode() {
        return code;
    }

    public String getMessage() {
        return message;
    }
}
