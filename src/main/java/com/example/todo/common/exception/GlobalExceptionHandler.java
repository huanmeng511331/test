package com.example.todo.common.exception;

import com.example.todo.common.constant.TodoErrorCode;
import com.example.todo.common.result.Result;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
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
