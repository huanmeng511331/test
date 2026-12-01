package com.dtazziboot.todo.support.exception;

import com.dtazziboot.todo.support.common.ErrorCode;

/**
 * 业务异常：携带统一错误码，由全局异常处理器转换为标准响应
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class BusinessException extends RuntimeException {

    private static final long serialVersionUID = 1L;

    /**
     * 错误码
     */
    private final String code;

    public BusinessException(ErrorCode errorCode) {
        this(errorCode.getCode(), errorCode.getMsg());
    }

    public BusinessException(ErrorCode errorCode, Throwable cause) {
        super(errorCode.getMsg(), cause);
        this.code = errorCode.getCode();
    }

    public BusinessException(String code, String message) {
        super(message);
        this.code = code;
    }

    public String getCode() {
        return code;
    }
}
