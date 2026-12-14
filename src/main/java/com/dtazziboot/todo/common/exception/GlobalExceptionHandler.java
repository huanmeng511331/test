package com.dtazziboot.todo.common.exception;

import com.dtazziboot.todo.common.constant.ErrorCode;
import com.dtazziboot.todo.common.model.ApiResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataAccessException;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.validation.BindException;
import org.springframework.validation.FieldError;
import org.springframework.web.HttpRequestMethodNotSupportedException;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.MissingServletRequestParameterException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.method.annotation.MethodArgumentTypeMismatchException;

/**
 * 全局异常处理器：业务异常返回对应错误码，其余统一转换为 {@code {code,msg,data}}
 *
 * @author AiWork
 * @date 2026/12/14
 */
@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    /**
     * 业务异常
     *
     * @param e 业务异常
     * @return 统一响应
     */
    @ExceptionHandler(BusinessException.class)
    public ResponseEntity<ApiResponse<Void>> handleBusinessException(BusinessException e) {
        ErrorCode errorCode = e.getErrorCode();
        // 校验失败属于用户输入问题，WARN 级别即可；系统类错误记 ERROR 并带堆栈
        if (errorCode.getHttpStatus() >= ErrorCode.SYSTEM_001.getHttpStatus()) {
            LOGGER.error("业务异常, code:{}", errorCode.getCode(), e);
        } else {
            LOGGER.warn("业务异常, code:{}, msg:{}", errorCode.getCode(), errorCode.getMsg());
        }
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 请求体解析失败 / 字段校验失败 / 参数类型不匹配，统一视为入参非法
     *
     * @param e 框架异常
     * @return 统一响应
     */
    @ExceptionHandler({MethodArgumentNotValidException.class, BindException.class,
            HttpMessageNotReadableException.class, MethodArgumentTypeMismatchException.class,
            MissingServletRequestParameterException.class})
    public ResponseEntity<ApiResponse<Void>> handleInvalidParam(Exception e) {
        LOGGER.warn("入参非法: {}", describe(e));
        ErrorCode errorCode = ErrorCode.TODO_007;
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 请求方法不支持
     *
     * @param e 框架异常
     * @return 统一响应
     */
    @ExceptionHandler(HttpRequestMethodNotSupportedException.class)
    public ResponseEntity<ApiResponse<Void>> handleMethodNotSupported(HttpRequestMethodNotSupportedException e) {
        LOGGER.warn("请求方法不支持: {}", e.getMessage());
        ErrorCode errorCode = ErrorCode.TODO_007;
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 数据库访问异常
     *
     * @param e 数据访问异常
     * @return 统一响应
     */
    @ExceptionHandler(DataAccessException.class)
    public ResponseEntity<ApiResponse<Void>> handleDataAccessException(DataAccessException e) {
        LOGGER.error("数据库访问异常", e);
        ErrorCode errorCode = ErrorCode.SYSTEM_002;
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 兜底异常，不向调用方暴露堆栈
     *
     * @param e 未预期异常
     * @return 统一响应
     */
    @ExceptionHandler(Exception.class)
    public ResponseEntity<ApiResponse<Void>> handleException(Exception e) {
        LOGGER.error("系统内部异常", e);
        ErrorCode errorCode = ErrorCode.SYSTEM_001;
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 提取入参非法原因，避免日志输出无信息量
     *
     * @param e 框架异常
     * @return 描述文本
     */
    private String describe(Exception e) {
        if (e instanceof MethodArgumentNotValidException validException) {
            FieldError fieldError = validException.getBindingResult().getFieldError();
            return fieldError == null ? e.getMessage() : fieldError.getField() + ":" + fieldError.getDefaultMessage();
        }
        if (e instanceof BindException bindException) {
            FieldError fieldError = bindException.getBindingResult().getFieldError();
            return fieldError == null ? e.getMessage() : fieldError.getField() + ":" + fieldError.getDefaultMessage();
        }
        return e.getMessage();
    }
}
