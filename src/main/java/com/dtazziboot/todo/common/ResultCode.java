package com.dtazziboot.todo.common;

/**
 * 统一结果码（对应系分 5.1.1.x 枚举：TODO_001~TODO_999）。
 */
public enum ResultCode {

    /** 成功。 */
    OK("OK", "SUCCESS"),
    /** 参数校验失败。 */
    PARAM_INVALID("TODO_001", "请求参数格式错误"),
    /** 未登录或登录态失效。 */
    UNAUTHORIZED("TODO_002", "未登录或登录态已失效"),
    /** 无权限访问当前租户数据。 */
    FORBIDDEN("TODO_003", "无权限访问当前租户数据"),
    /** 功能已关闭。 */
    FEATURE_DISABLED("TODO_004", "待办新增功能暂不可用，请稍后重试"),
    /** 系统异常。 */
    SYSTEM_ERROR("TODO_999", "系统异常，请稍后重试");

    private final String code;
    private final String msg;

    ResultCode(String code, String msg) {
        this.code = code;
        this.msg = msg;
    }

    public String getCode() {
        return code;
    }

    public String getMsg() {
        return msg;
    }
}
