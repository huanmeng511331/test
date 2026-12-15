package com.example.todo.common;

/**
 * 统一错误码，格式 {MODULE}_{SEQ}。
 */
public enum ErrorCode {

    OK("OK", "SUCCESS"),
    TODO_001("TODO_001", "事项名称不能为空"),
    TODO_002("TODO_002", "事项名称长度超限"),
    TODO_003("TODO_003", "事项描述长度超限"),
    TODO_004("TODO_004", "已存在相同幂等键的创建请求"),
    TODO_005("TODO_005", "待办事项保存失败"),
    COMMON_001("COMMON_001", "未登录或登录态失效"),
    COMMON_002("COMMON_002", "参数格式错误"),
    COMMON_003("COMMON_003", "请求过于频繁"),
    COMMON_004("COMMON_004", "服务暂不可用"),
    COMMON_005("COMMON_005", "系统异常，请稍后重试");

    private final String code;
    private final String message;

    ErrorCode(String code, String message) {
        this.code = code;
        this.message = message;
    }

    public String getCode() {
        return code;
    }

    public String getMessage() {
        return message;
    }
}
