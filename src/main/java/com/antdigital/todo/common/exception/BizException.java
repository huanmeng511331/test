package com.antdigital.todo.common.exception;

import org.springframework.http.HttpStatus;

/**
 * 业务异常：携带错误码、可读提示与 HTTP 状态码。
 *
 * @author AiWork
 */
public class BizException extends RuntimeException {

    private static final long serialVersionUID = 1L;

    private final TodoErrorEnum error;

    public BizException(TodoErrorEnum error) {
        this(error, error.getMessage());
    }

    public BizException(TodoErrorEnum error, String message) {
        super(message);
        this.error = error;
    }

    public BizException(TodoErrorEnum error, String message, Throwable cause) {
        super(message, cause);
        this.error = error;
    }

    public String getErrorCode() {
        return error.getCode();
    }

    public HttpStatus getHttpStatus() {
        return error.getHttpStatus();
    }
}
