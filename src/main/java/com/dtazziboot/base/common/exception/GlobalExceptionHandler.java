package com.dtazziboot.base.common.exception;

import com.dtazziboot.base.common.model.ApiResponse;
import lombok.extern.slf4j.Slf4j;
import org.springframework.http.HttpStatus;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.web.HttpRequestMethodNotSupportedException;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.MissingServletRequestParameterException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.method.annotation.MethodArgumentTypeMismatchException;

/**
 * 全局异常处理器：业务异常透出模块错误码，框架层参数绑定统一 400，
 * 未归类异常兜底为系统错误（系分 5.1.2 异常场景约定）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Slf4j
@RestControllerAdvice
public class GlobalExceptionHandler {

    /**
     * 业务异常：HTTP 200 + 模块错误码
     *
     * @param e 业务异常
     * @return 统一出参
     */
    @ExceptionHandler(BizException.class)
    public ApiResponse<Void> handleBizException(BizException e) {
        log.warn("business error, code: {}, msg: {}", e.getCode(), e.getMessage());
        return ApiResponse.error(e.getCode(), e.getMessage());
    }

    /**
     * 框架层参数绑定异常：HTTP 400（系分：请求体非 JSON/缺 body 统一返回 400）
     *
     * @param e 参数异常
     * @return 统一出参
     */
    @ExceptionHandler({HttpMessageNotReadableException.class, MethodArgumentNotValidException.class,
            MissingServletRequestParameterException.class, MethodArgumentTypeMismatchException.class,
            HttpRequestMethodNotSupportedException.class})
    @ResponseStatus(HttpStatus.BAD_REQUEST)
    public ApiResponse<Void> handleParamException(Exception e) {
        log.warn("param binding error: {}", e.getMessage());
        return ApiResponse.error(CommonErrorCodeEnum.PARAM_INVALID);
    }

    /**
     * 未归类异常兜底：HTTP 500
     *
     * @param e 未知异常
     * @return 统一出参
     */
    @ExceptionHandler(Exception.class)
    @ResponseStatus(HttpStatus.INTERNAL_SERVER_ERROR)
    public ApiResponse<Void> handleUnexpectedException(Exception e) {
        log.error("unexpected error, errorMessage: {}", e.getMessage(), e);
        return ApiResponse.error(CommonErrorCodeEnum.SYSTEM_ERROR);
    }
}
