package com.antdigital.todo.common.exception;

import com.antdigital.todo.common.api.ApiResult;
import com.antdigital.todo.common.context.TraceContextHolder;
import jakarta.validation.ConstraintViolationException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.validation.BindException;
import org.springframework.web.HttpMediaTypeNotSupportedException;
import org.springframework.web.HttpRequestMethodNotSupportedException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.servlet.resource.NoResourceFoundException;

/**
 * 全局异常处理器：把异常统一转换为 {@code {result, msg, data}} 结构与对应 HTTP 状态码。
 *
 * <p>日志记录错误码、异常类型、traceId 与调用者上下文，不记录事项描述原文；
 * 4xx 调用方错误保留原始 HTTP 状态，避免被统一映射为 TODO_500 而污染系统异常告警。</p>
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
            LOGGER.error("biz exception, errorCode={}, message={}, traceId={}, tenantId={}, creator={}",
                    ex.getErrorCode(), ex.getMessage(), TraceContextHolder.getTraceId(),
                    TraceContextHolder.getTenantId(), TraceContextHolder.getCreator(), ex);
        } else {
            LOGGER.warn("biz exception, errorCode={}, message={}, traceId={}, tenantId={}, creator={}",
                    ex.getErrorCode(), ex.getMessage(), TraceContextHolder.getTraceId(),
                    TraceContextHolder.getTenantId(), TraceContextHolder.getCreator());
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
        LOGGER.warn("request param invalid, fieldErrorCount={}, traceId={}", ex.getFieldErrorCount(),
                TraceContextHolder.getTraceId());
        return buildParamInvalidResponse(message);
    }

    @ExceptionHandler(ConstraintViolationException.class)
    public ResponseEntity<ApiResult<Void>> handleConstraintViolationException(ConstraintViolationException ex) {
        LOGGER.warn("request param invalid, violationCount={}, traceId={}", ex.getConstraintViolations().size(),
                TraceContextHolder.getTraceId());
        return buildParamInvalidResponse(TodoErrorEnum.PARAM_INVALID.getMessage());
    }

    @ExceptionHandler(HttpMessageNotReadableException.class)
    public ResponseEntity<ApiResult<Void>> handleHttpMessageNotReadableException(HttpMessageNotReadableException ex) {
        LOGGER.warn("request body unreadable, message={}, traceId={}", ex.getMessage(),
                TraceContextHolder.getTraceId());
        return buildParamInvalidResponse(TodoErrorEnum.PARAM_INVALID.getMessage());
    }

    @ExceptionHandler(HttpRequestMethodNotSupportedException.class)
    public ResponseEntity<ApiResult<Void>> handleMethodNotSupported(HttpRequestMethodNotSupportedException ex) {
        LOGGER.warn("request method not supported, method={}, traceId={}", ex.getMethod(),
                TraceContextHolder.getTraceId());
        return buildClientErrorResponse(HttpStatus.METHOD_NOT_ALLOWED, "请求方法不支持");
    }

    @ExceptionHandler(HttpMediaTypeNotSupportedException.class)
    public ResponseEntity<ApiResult<Void>> handleMediaTypeNotSupported(HttpMediaTypeNotSupportedException ex) {
        LOGGER.warn("request media type not supported, contentType={}, traceId={}", ex.getContentType(),
                TraceContextHolder.getTraceId());
        return buildClientErrorResponse(HttpStatus.UNSUPPORTED_MEDIA_TYPE, "请求内容类型不支持");
    }

    @ExceptionHandler(NoResourceFoundException.class)
    public ResponseEntity<ApiResult<Void>> handleNoResourceFound(NoResourceFoundException ex) {
        LOGGER.warn("request resource not found, resourcePath={}, traceId={}", ex.getResourcePath(),
                TraceContextHolder.getTraceId());
        return buildClientErrorResponse(HttpStatus.NOT_FOUND, "请求资源不存在");
    }

    @ExceptionHandler(Exception.class)
    public ResponseEntity<ApiResult<Void>> handleException(Exception ex) {
        LOGGER.error("system exception, type={}, traceId={}, tenantId={}, creator={}",
                ex.getClass().getName(), TraceContextHolder.getTraceId(), TraceContextHolder.getTenantId(),
                TraceContextHolder.getCreator(), ex);
        return ResponseEntity.status(TodoErrorEnum.SYSTEM_ERROR.getHttpStatus())
                .body(ApiResult.failure(TodoErrorEnum.SYSTEM_ERROR.getCode(),
                        TodoErrorEnum.SYSTEM_ERROR.getMessage()));
    }

    private ResponseEntity<ApiResult<Void>> buildParamInvalidResponse(String message) {
        return ResponseEntity.status(TodoErrorEnum.PARAM_INVALID.getHttpStatus())
                .body(ApiResult.failure(TodoErrorEnum.PARAM_INVALID.getCode(), message));
    }

    /**
     * 构造调用方错误响应：保留真实 HTTP 状态；响应体沿用 TODO_001 错误码，避免随意新增错误码。
     *
     * @param httpStatus 真实 HTTP 状态
     * @param message    提示信息
     * @return 统一结构的错误响应
     */
    private ResponseEntity<ApiResult<Void>> buildClientErrorResponse(HttpStatus httpStatus, String message) {
        return ResponseEntity.status(httpStatus)
                .body(ApiResult.failure(TodoErrorEnum.PARAM_INVALID.getCode(), message));
    }
}
