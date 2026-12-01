package com.example.todo.common.exception;

import com.example.todo.common.constant.TodoErrorCode;
import com.example.todo.common.result.Result;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.validation.FieldError;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

/**
 * 全局异常处理器，将异常统一转换为 {code, msg, data} 出参
 *
 * @author AiWork
 * @date 2026/12/01
 */
@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    /**
     * 处理业务异常
     *
     * @param e 业务异常
     * @return 失败响应
     */
    @ExceptionHandler(BusinessException.class)
    public Result<Void> handleBusinessException(BusinessException e) {
        return Result.fail(e.getCode(), e.getMessage());
    }

    /**
     * 处理请求参数校验异常，将字段校验失败映射为对应错误码
     *
     * @param e 参数校验异常
     * @return 失败响应
     */
    @ExceptionHandler(MethodArgumentNotValidException.class)
    public Result<Void> handleMethodArgumentNotValid(MethodArgumentNotValidException e) {
        FieldError fieldError = e.getBindingResult().getFieldError();
        TodoErrorCode errorCode = resolveFieldError(fieldError);
        return Result.fail(errorCode.getCode(), errorCode.getMessage());
    }

    /**
     * 将字段校验错误映射为业务错误码
     *
     * @param fieldError 字段校验错误，可能为 null
     * @return 业务错误码
     */
    private TodoErrorCode resolveFieldError(FieldError fieldError) {
        if (fieldError == null) {
            return TodoErrorCode.SYSTEM_ERROR;
        }
        if ("title".equals(fieldError.getField())) {
            return TodoErrorCode.TITLE_EMPTY;
        }
        return TodoErrorCode.SYSTEM_ERROR;
    }

    /**
     * 处理其他未预期异常
     *
     * @param e 异常
     * @return 系统内部异常响应
     */
    @ExceptionHandler(Exception.class)
    public Result<Void> handleException(Exception e) {
        LOGGER.error("系统内部异常", e);
        return Result.fail(TodoErrorCode.SYSTEM_ERROR.getCode(), TodoErrorCode.SYSTEM_ERROR.getMessage());
    }
}
