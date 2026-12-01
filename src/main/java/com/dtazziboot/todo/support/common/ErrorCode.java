package com.dtazziboot.todo.support.common;

/**
 * 统一错误码与提示信息定义
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum ErrorCode {

    /** 事项名称必填 */
    TODO_TITLE_REQUIRED("TODO_001", "事项名称不能为空"),

    /** 事项名称超长 */
    TODO_TITLE_TOO_LONG("TODO_002", "事项名称不能超过100个字符"),

    /** 事项描述超长 */
    TODO_CONTENT_TOO_LONG("TODO_003", "事项描述不能超过1000个字符"),

    /** 优先级取值非法 */
    TODO_PRIORITY_INVALID("TODO_004", "优先级取值非法"),

    /** 幂等键格式非法 */
    TODO_REQUEST_ID_INVALID("TODO_005", "幂等键长度或字符非法"),

    /** 请求频率超限 */
    TODO_RATE_LIMITED("TODO_006", "请求过于频繁，请稍后重试"),

    /** 重复请求处理中 */
    TODO_DUPLICATED_PROCESSING("TODO_007", "重复请求正在处理中，请稍后重试"),

    /** 数据存储异常 */
    TODO_STORAGE_ERROR("TODO_009", "数据存储异常，请稍后重试"),

    /** 创建功能已停用（应急开关关闭） */
    TODO_FEATURE_DISABLED("TODO_010", "待办事项创建功能已停用"),

    /** 未登录或登录态失效 */
    COMMON_NOT_LOGIN("COMMON_001", "未登录或登录态失效"),

    /** 身份信息缺失 */
    COMMON_IDENTITY_MISSING("COMMON_002", "身份信息缺失"),

    /** 请求格式错误 */
    COMMON_BAD_REQUEST("COMMON_400", "请求格式错误"),

    /** 系统未知异常 */
    COMMON_UNKNOWN("COMMON_500", "系统繁忙，请稍后重试");

    /**
     * 错误码
     */
    private final String code;

    /**
     * 可读提示信息
     */
    private final String msg;

    ErrorCode(String code, String msg) {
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
