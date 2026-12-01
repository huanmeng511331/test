package com.dtazziboot.todo.support.web;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.common.Result;
import com.dtazziboot.todo.support.exception.BusinessException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

/**
 * 全局异常处理：业务异常统一转换为 {result, msg, data}，HTTP 恒为 200
 *
 * @author AiWork
 * @date 2026/12/01
 */
@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger logger = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    /**
     * 处理业务异常
     *
     * @param e 业务异常
     * @return 标准失败响应
     */
    @ExceptionHandler(BusinessException.class)
    public Result<Void> handleBusinessException(BusinessException e) {
        logger.warn("business exception, code={}, msg={}", e.getCode(), e.getMessage());
        return Result.failure(e.getCode(), e.getMessage());
    }

    /**
     * 处理请求体解析失败（非 JSON、字段类型不符等）
     *
     * @param e 解析异常
     * @return 标准失败响应
     */
    @ExceptionHandler(HttpMessageNotReadableException.class)
    public Result<Void> handleNotReadable(HttpMessageNotReadableException e) {
        logger.warn("request body unreadable: {}", e.getMessage());
        return Result.failure(ErrorCode.COMMON_BAD_REQUEST.getCode(), ErrorCode.COMMON_BAD_REQUEST.getMsg());
    }

    /**
     * 处理参数校验失败
     *
     * @param e 校验异常
     * @return 标准失败响应
     */
    @ExceptionHandler(MethodArgumentNotValidException.class)
    public Result<Void> handleArgumentNotValid(MethodArgumentNotValidException e) {
        String message = e.getBindingResult().getFieldErrors().isEmpty()
                ? ErrorCode.COMMON_BAD_REQUEST.getMsg()
                : e.getBindingResult().getFieldErrors().get(0).getDefaultMessage();
        logger.warn("argument not valid: {}", message);
        return Result.failure(ErrorCode.COMMON_BAD_REQUEST.getCode(), message);
    }

    /**
     * 兜底处理未知异常，不向调用方暴露内部细节
     *
     * @param e 未知异常
     * @return 标准失败响应
     */
    @ExceptionHandler(Exception.class)
    public Result<Void> handleUnknownException(Exception e) {
        logger.error("unknown exception occurred, msg:{}", e.getMessage(), e);
        return Result.failure(ErrorCode.COMMON_UNKNOWN.getCode(), ErrorCode.COMMON_UNKNOWN.getMsg());
    }
}
