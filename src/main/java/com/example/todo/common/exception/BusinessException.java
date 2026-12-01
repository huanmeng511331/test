package com.example.todo.common.exception;

import com.example.todo.common.constant.TodoErrorCode;

/**
 * 业务异常
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class BusinessException extends RuntimeException {

    private final String code;

    public BusinessException(TodoErrorCode errorCode) {
        super(errorCode.getMessage());
        this.code = errorCode.getCode();
    }

    public String getCode() {
        return code;
    }
}
