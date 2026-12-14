package com.dtazziboot.todo.common.exception;

import com.dtazziboot.todo.common.constant.ErrorCode;

/**
 * 业务异常：携带统一错误码，由全局异常处理器转换为统一响应
 *
 * @author AiWork
 * @date 2026/12/14
 */
public class BusinessException extends RuntimeException {

    private static final long serialVersionUID = 1L;

    /**
     * 业务错误码
     */
    private final ErrorCode errorCode;

    /**
     * 构造业务异常
     *
     * @param errorCode 业务错误码
     */
    public BusinessException(ErrorCode errorCode) {
        super(errorCode.getMsg());
        this.errorCode = errorCode;
    }

    /**
     * 构造业务异常
     *
     * @param errorCode 业务错误码
     * @param cause     根因异常
     */
    public BusinessException(ErrorCode errorCode, Throwable cause) {
        super(errorCode.getMsg(), cause);
        this.errorCode = errorCode;
    }

    /**
     * 获取业务错误码
     *
     * @return 业务错误码
     */
    public ErrorCode getErrorCode() {
        return errorCode;
    }
}
