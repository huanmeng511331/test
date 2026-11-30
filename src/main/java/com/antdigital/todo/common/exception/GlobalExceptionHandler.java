package com.antdigital.todo.common.exception;

import com.antdigital.todo.common.api.ApiResult;
import jakarta.validation.ConstraintViolationException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.validation.BindException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

/**
 * 全局异常处理器：把异常统一转换为 {@code {result, msg, data}} 结构与对应 HTTP 状态码。
 *
 * <p>日志只记录错误码、异常类型与案发现场标识，不记录事项描述原文。</p>
 *
 * @author AiWork
 */
@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    /** 限流场景建议的重试间隔（秒）。 */
    private static final String RETRY_AFTER_SECONDS = "1";

    @ExceptionHandler(BizException.class)
    public ResponseEntity<ApiResult<Void>> handleBizException(BizException ex) {
        HttpStatus httpStatus = ex.getHttpStatus();
        if (httpStatus.is5xxServerError()) {
            LOGGER.error("biz exception, errorCode={}, message={}", ex.getErrorCode(), ex.getMessage(), ex);
        } else {
            LOGGER.warn("biz exception, errorCode={}, message={}", ex.getErrorCode(), ex.getMessage());
        }
        ResponseEntity.BodyBuilder builder = ResponseEntity.status(httpStatus);
        if (HttpStatus.TOO_MANY_REQUESTS.equals(httpStatus)) {
            builder.header(HttpHeaders.RETRY_AFTER, RETRY_AFTER_SECONDS);
        }
        return builder.body(ApiResult.failure(ex.getErrorCode(), ex.getMessage()));
    }

    @ExceptionHandler(BindException.class)
    public ResponseEntity<ApiResult<Void>> handleBindException(BindException ex) {
        String message = ex.getFieldErrors().isEmpty()
                ? TodoErrorEnum.PARAM_INVALID.getMessage()
                : ex.getFieldErrors().get(0).getDefaultMessage();
        LOGGER.warn("request param invalid, fieldErrorCount={}", ex.getFieldErrorCount());
        return buildParamInvalidResponse(message);
    }

    @ExceptionHandler(ConstraintViolationException.class)
    public ResponseEntity<ApiResult<Void>> handleConstraintViolationException(ConstraintViolationException ex) {
        LOGGER.warn("request param invalid, violationCount={}", ex.getConstraintViolations().size());
        return buildParamInvalidResponse(TodoErrorEnum.PARAM_INVALID.getMessage());
    }

    @ExceptionHandler(HttpMessageNotReadableException.class)
    public ResponseEntity<ApiResult<Void>> handleHttpMessageNotReadableException(HttpMessageNotReadableException ex) {
        LOGGER.warn("request body unreadable, message={}", ex.getMessage());
        return buildParamInvalidResponse(TodoErrorEnum.PARAM_INVALID.getMessage());
    }

    @ExceptionHandler(Exception.class)
    public ResponseEntity<ApiResult<Void>> handleException(Exception ex) {
        LOGGER.error("system exception, type={}", ex.getClass().getName(), ex);
        return ResponseEntity.status(TodoErrorEnum.SYSTEM_ERROR.getHttpStatus())
                .body(ApiResult.failure(TodoErrorEnum.SYSTEM_ERROR.getCode(),
                        TodoErrorEnum.SYSTEM_ERROR.getMessage()));
    }

    private ResponseEntity<ApiResult<Void>> buildParamInvalidResponse(String message) {
        return ResponseEntity.status(TodoErrorEnum.PARAM_INVALID.getHttpStatus())
                .body(ApiResult.failure(TodoErrorEnum.PARAM_INVALID.getCode(), message));
    }
}
