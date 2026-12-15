package com.dtazziboot.todo.exception;

import com.dtazziboot.todo.common.Result;
import com.dtazziboot.todo.common.ResultCode;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

/**
 * 全局异常处理：统一转换为 {code, msg, data} 结构。
 */
@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    @ExceptionHandler(BizException.class)
    public Result<Void> handleBizException(BizException ex) {
        LOGGER.warn("业务异常, code={}, msg={}", ex.getResultCode().getCode(), ex.getMessage());
        return Result.failure(ex.getResultCode(), ex.getMessage());
    }

    @ExceptionHandler(MethodArgumentNotValidException.class)
    public Result<Void> handleValidException(MethodArgumentNotValidException ex) {
        String message = ex.getBindingResult().getFieldErrors().stream()
                .map(fieldError -> fieldError.getDefaultMessage())
                .findFirst()
                .orElse(ResultCode.PARAM_INVALID.getMsg());
        LOGGER.warn("参数校验失败, msg={}", message);
        return Result.failure(ResultCode.PARAM_INVALID, message);
    }

    @ExceptionHandler(HttpMessageNotReadableException.class)
    public Result<Void> handleMessageNotReadable(HttpMessageNotReadableException ex) {
        LOGGER.warn("请求体解析失败, msg={}", ex.getMessage());
        return Result.failure(ResultCode.PARAM_INVALID, "请求参数格式错误");
    }

    @ExceptionHandler(Exception.class)
    public Result<Void> handleException(Exception ex) {
        LOGGER.error("系统异常", ex);
        return Result.failure(ResultCode.SYSTEM_ERROR);
    }
}
