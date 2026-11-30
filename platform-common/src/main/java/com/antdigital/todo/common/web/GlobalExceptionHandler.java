package com.antdigital.todo.common.web;

import com.antdigital.todo.common.api.ApiResponse;
import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpHeaders;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.validation.BindException;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

/**
 * 全局异常处理：把内部异常转换为统一出参与 HTTP 状态码。
 *
 * <p>异常堆栈只写内网日志，对外仅返回标准错误码与用户提示。</p>
 */
@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    /**
     * 处理业务异常。
     *
     * @param exception 业务异常
     * @return 统一出参，HTTP 状态取结果码定义
     */
    @ExceptionHandler(BusinessException.class)
    public ResponseEntity<ApiResponse<Void>> handleBusinessException(BusinessException exception) {
        ResultCodeEnum resultCode = exception.getResultCode();
        LOGGER.warn("业务异常, code={}, message={}", resultCode.getCode(), exception.getMessage());
        ResponseEntity.BodyBuilder builder = ResponseEntity.status(resultCode.getHttpStatus());
        Integer retryAfterSeconds = exception.getRetryAfterSeconds();
        if (retryAfterSeconds != null) {
            builder.header(HttpHeaders.RETRY_AFTER, String.valueOf(retryAfterSeconds));
        }
        return builder.body(ApiResponse.error(resultCode));
    }

    /**
     * 处理报文不可解析、字段类型错误等入参格式问题。
     *
     * @param exception 入参异常
     * @return {@code TODO_001}
     */
    @ExceptionHandler({HttpMessageNotReadableException.class, MethodArgumentNotValidException.class,
            BindException.class, IllegalArgumentException.class})
    public ResponseEntity<ApiResponse<Void>> handleInvalidRequest(Exception exception) {
        LOGGER.warn("请求参数非法, type={}, message={}",
                exception.getClass().getSimpleName(), exception.getMessage());
        return ResponseEntity.status(ResultCodeEnum.TODO_001.getHttpStatus())
                .body(ApiResponse.error(ResultCodeEnum.TODO_001));
    }

    /**
     * 兜底处理未预期异常，避免堆栈透出到调用方。
     *
     * @param exception 系统异常
     * @return {@code TODO_006}
     */
    @ExceptionHandler(Exception.class)
    public ResponseEntity<ApiResponse<Void>> handleSystemException(Exception exception) {
        LOGGER.error("系统异常, type={}", exception.getClass().getSimpleName(), exception);
        return ResponseEntity.status(ResultCodeEnum.TODO_006.getHttpStatus())
                .body(ApiResponse.error(ResultCodeEnum.TODO_006));
    }
}
