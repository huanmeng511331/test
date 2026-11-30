package com.antdigital.todo.common.api;

import org.springframework.http.HttpStatus;

/**
 * 统一结果码。
 *
 * <p>格式为 {@code {MODULE}_{SEQ}}，模块码大写、序号三位递增；成功固定为 {@code OK}。</p>
 */
public enum ResultCodeEnum {

    /** 成功。 */
    OK("OK", HttpStatus.OK, "SUCCESS"),

    /** 入参格式非法：缺字段、类型错误、报文不可解析、幂等标识格式非法。 */
    TODO_001("TODO_001", HttpStatus.BAD_REQUEST, "请求参数有误，请检查后重试"),

    /** 事项名称为空。 */
    TODO_002("TODO_002", HttpStatus.BAD_REQUEST, "请填写事项名称"),

    /** 事项名称超长。 */
    TODO_003("TODO_003", HttpStatus.BAD_REQUEST, "事项名称不能超过 128 个字符"),

    /** 事项描述超长。 */
    TODO_004("TODO_004", HttpStatus.BAD_REQUEST, "事项描述不能超过 1024 个字符"),

    /** 未登录或登录态失效。 */
    TODO_005("TODO_005", HttpStatus.UNAUTHORIZED, "登录已失效，请重新登录"),

    /** 创建失败（数据库不可用、超时、写入异常）。 */
    TODO_006("TODO_006", HttpStatus.INTERNAL_SERVER_ERROR, "创建失败，请稍后重试"),

    /** 审计留痕失败，业务已回滚。 */
    TODO_007("TODO_007", HttpStatus.INTERNAL_SERVER_ERROR, "创建失败，请稍后重试"),

    /** 触发创建限流。 */
    TODO_008("TODO_008", HttpStatus.TOO_MANY_REQUESTS, "操作过于频繁，请稍后再试"),

    /** 创建功能开关关闭或未命中灰度。 */
    TODO_009("TODO_009", HttpStatus.SERVICE_UNAVAILABLE, "功能维护中，暂停创建"),

    /** 操作日志写入失败（内部码，对外统一转换为 {@code TODO_007}）。 */
    AUDIT_001("AUDIT_001", HttpStatus.INTERNAL_SERVER_ERROR, "创建失败，请稍后重试");

    private final String code;

    private final HttpStatus httpStatus;

    private final String message;

    ResultCodeEnum(String code, HttpStatus httpStatus, String message) {
        this.code = code;
        this.httpStatus = httpStatus;
        this.message = message;
    }

    /**
     * 获取结果码字符串。
     *
     * @return 结果码，形如 {@code TODO_002}
     */
    public String getCode() {
        return code;
    }

    /**
     * 获取对应的 HTTP 状态码。
     *
     * @return HTTP 状态码
     */
    public HttpStatus getHttpStatus() {
        return httpStatus;
    }

    /**
     * 获取面向用户的中文提示。
     *
     * @return 用户提示
     */
    public String getMessage() {
        return message;
    }
}
