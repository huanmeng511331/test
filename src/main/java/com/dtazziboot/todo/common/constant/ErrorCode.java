package com.dtazziboot.todo.common.constant;

/**
 * 统一错误码定义（系分 4.5 / 5.2.1.4）
 *
 * @author AiWork
 * @date 2026/12/14
 */
public enum ErrorCode {
    /** 成功 */
    OK("OK", "SUCCESS", 200),

    /** 系统内部错误 */
    SYSTEM_001("SYSTEM_001", "系统内部错误", 500),
    /** 依赖服务（数据库）不可用 / 功能维护中 */
    SYSTEM_002("SYSTEM_002", "功能维护中，请稍后重试", 503),
    /** 请求过于频繁，被限流 */
    SYSTEM_003("SYSTEM_003", "请求过于频繁，请稍后重试", 429),

    /** 未登录或登录态失效 */
    AUTH_001("AUTH_001", "未登录或登录态失效", 401),
    /** 无权限访问该资源 */
    AUTH_002("AUTH_002", "无权限访问该资源", 403),

    /** 事项名称不能为空 */
    TODO_001("TODO_001", "事项名称不能为空", 400),
    /** 事项名称超长（>128 字符） */
    TODO_002("TODO_002", "事项名称不能超过128个字符", 400),
    /** 事项描述超长（>1024 字符） */
    TODO_003("TODO_003", "事项描述不能超过1024个字符", 400),
    /** request_id 格式非法 */
    TODO_004("TODO_004", "requestId格式非法，仅允许字母、数字、- 和 _，且不超过64个字符", 400),
    /** 待办事项不存在 */
    TODO_005("TODO_005", "待办事项不存在", 404),
    /** 创建待办失败（数据库写入异常） */
    TODO_006("TODO_006", "创建待办失败，请稍后重试", 500),
    /** 入参非法（通用字段校验失败） */
    TODO_007("TODO_007", "入参非法", 400);

    /**
     * 错误码
     */
    private final String code;

    /**
     * 用户可读提示信息
     */
    private final String msg;

    /**
     * 对应 HTTP 状态码
     */
    private final int httpStatus;

    ErrorCode(String code, String msg, int httpStatus) {
        this.code = code;
        this.msg = msg;
        this.httpStatus = httpStatus;
    }

    /**
     * 获取错误码
     *
     * @return 错误码
     */
    public String getCode() {
        return code;
    }

    /**
     * 获取提示信息
     *
     * @return 提示信息
     */
    public String getMsg() {
        return msg;
    }

    /**
     * 获取 HTTP 状态码
     *
     * @return HTTP 状态码
     */
    public int getHttpStatus() {
        return httpStatus;
    }

    /**
     * 根据错误码匹配枚举，用于外部错误码（如框架层）反查
     *
     * @param code 错误码
     * @return 匹配的枚举，未匹配返回 SYSTEM_001
     */
    public static ErrorCode of(String code) {
        for (ErrorCode errorCode : values()) {
            if (errorCode.code.equals(code)) {
                return errorCode;
            }
        }
        return SYSTEM_001;
    }
}
