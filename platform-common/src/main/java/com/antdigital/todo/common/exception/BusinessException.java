package com.antdigital.todo.common.exception;

import com.antdigital.todo.common.api.ResultCodeEnum;

/**
 * 业务异常。
 *
 * <p>携带统一结果码，由 {@code GlobalExceptionHandler} 统一转换为标准出参。</p>
 */
public class BusinessException extends RuntimeException {

    private static final long serialVersionUID = 1L;

    private final transient ResultCodeEnum resultCode;

    private final transient Integer retryAfterSeconds;

    /**
     * 使用结果码自带的用户提示构造异常。
     *
     * @param resultCode 结果码
     */
    public BusinessException(ResultCodeEnum resultCode) {
        super(resultCode.getMessage());
        this.resultCode = resultCode;
        this.retryAfterSeconds = null;
    }

    /**
     * 使用自定义用户提示构造异常。
     *
     * @param resultCode 结果码
     * @param message    面向用户的提示
     */
    public BusinessException(ResultCodeEnum resultCode, String message) {
        super(message);
        this.resultCode = resultCode;
        this.retryAfterSeconds = null;
    }

    /**
     * 包装底层异常构造业务异常，保留原始堆栈用于内网排查。
     *
     * @param resultCode 结果码
     * @param cause      底层异常
     */
    public BusinessException(ResultCodeEnum resultCode, Throwable cause) {
        super(resultCode.getMessage(), cause);
        this.resultCode = resultCode;
        this.retryAfterSeconds = null;
    }

    /**
     * 构造带重试间隔提示的业务异常，用于 {@code TODO_008} 等限流场景。
     *
     * @param resultCode        结果码
     * @param retryAfterSeconds 建议重试间隔（秒），将回写为 {@code Retry-After} 响应头
     */
    public BusinessException(ResultCodeEnum resultCode, int retryAfterSeconds) {
        super(resultCode.getMessage());
        this.resultCode = resultCode;
        this.retryAfterSeconds = retryAfterSeconds;
    }

    public ResultCodeEnum getResultCode() {
        return resultCode;
    }

    /**
     * 获取建议重试间隔。
     *
     * @return 秒数；非限流类异常返回 {@code null}
     */
    public Integer getRetryAfterSeconds() {
        return retryAfterSeconds;
    }

    /**
     * 获取结果码字符串。
     *
     * @return 结果码，形如 {@code TODO_006}
     */
    public String getCode() {
        return resultCode.getCode();
    }
}
