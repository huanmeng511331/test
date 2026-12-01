package com.dtazziboot.base.common.exception;

/**
 * 应用级通用错误码（框架层参数绑定、未捕获系统异常）
 *
 * @author AiWork
 * @date 2026/12/01
 */
public enum CommonErrorCodeEnum implements ErrorCode {

    /**
     * 请求参数错误（请求体非 JSON、缺参、类型不匹配等）
     */
    PARAM_INVALID("COMMON_400", "请求参数错误"),

    /**
     * 系统内部错误（未归类异常兜底）
     */
    SYSTEM_ERROR("COMMON_500", "系统内部错误，请稍后重试");

    private final String code;

    private final String message;

    CommonErrorCodeEnum(String code, String message) {
        this.code = code;
        this.message = message;
    }

    @Override
    public String getCode() {
        return code;
    }

    @Override
    public String getMessage() {
        return message;
    }
}
