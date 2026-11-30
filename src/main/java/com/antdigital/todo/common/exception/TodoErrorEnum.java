package com.antdigital.todo.common.exception;

import org.springframework.http.HttpStatus;

/**
 * 待办事项模块错误码（系分 5.1.2 W01 错误码表）。
 *
 * @author AiWork
 */
public enum TodoErrorEnum {

    /** 成功。 */
    OK("OK", "SUCCESS", HttpStatus.OK),

    /** 参数校验失败。 */
    PARAM_INVALID("TODO_001", "参数校验失败", HttpStatus.BAD_REQUEST),

    /** 幂等键冲突：同一 requestId 已存在且入参内容不一致。 */
    IDEMPOTENT_CONFLICT("TODO_002", "同一请求标识已存在内容不一致的待办事项", HttpStatus.CONFLICT),

    /** 创建频率超限。 */
    RATE_LIMITED("TODO_003", "创建频率超限，请稍后重试", HttpStatus.TOO_MANY_REQUESTS),

    /** 创建功能已关闭；用 503 表达「服务暂不可用」，避免与权限不足（403）混淆。 */
    FEATURE_CLOSED("TODO_004", "功能暂未开放", HttpStatus.SERVICE_UNAVAILABLE),

    /** 登录态缺失或过期。 */
    UNAUTHORIZED("UNAUTHORIZED", "登录态缺失或已过期", HttpStatus.UNAUTHORIZED),

    /** 系统异常。 */
    SYSTEM_ERROR("TODO_500", "系统异常，请稍后重试", HttpStatus.INTERNAL_SERVER_ERROR);

    private final String code;

    private final String message;

    private final HttpStatus httpStatus;

    TodoErrorEnum(String code, String message, HttpStatus httpStatus) {
        this.code = code;
        this.message = message;
        this.httpStatus = httpStatus;
    }

    public String getCode() {
        return code;
    }

    public String getMessage() {
        return message;
    }

    public HttpStatus getHttpStatus() {
        return httpStatus;
    }
}
