package com.dtazziboot.base.common.exception;

/**
 * 业务异常：携带模块错误码，由全局异常处理器统一转换为标准出参
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class BizException extends RuntimeException {

    private final transient ErrorCode errorCode;

    public BizException(ErrorCode errorCode) {
        super(errorCode.getMessage());
        this.errorCode = errorCode;
    }

    public String getCode() {
        return errorCode.getCode();
    }

    public ErrorCode getErrorCode() {
        return errorCode;
    }
}
