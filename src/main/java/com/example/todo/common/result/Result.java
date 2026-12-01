package com.example.todo.common.result;

import com.example.todo.common.constant.TodoErrorCode;

/**
 * 通用出参结构，形如 {code, msg, data}
 *
 * @param <T> 业务数据类型
 * @author AiWork
 * @date 2026/12/01
 */
public class Result<T> {

    /** 结果码 */
    private String code;

    /** 提示信息 */
    private String msg;

    /** 业务数据 */
    private T data;

    public Result() {
    }

    public Result(String code, String msg, T data) {
        this.code = code;
        this.msg = msg;
        this.data = data;
    }

    /**
     * 构建成功响应
     *
     * @param data 业务数据
     * @param <T>  数据类型
     * @return 成功响应
     */
    public static <T> Result<T> success(T data) {
        return new Result<>(TodoErrorCode.SUCCESS.getCode(), TodoErrorCode.SUCCESS.getMessage(), data);
    }

    /**
     * 构建失败响应
     *
     * @param code 错误码
     * @param msg  提示信息
     * @param <T>  数据类型
     * @return 失败响应
     */
    public static <T> Result<T> fail(String code, String msg) {
        return new Result<>(code, msg, null);
    }

    public String getCode() {
        return code;
    }

    public void setCode(String code) {
        this.code = code;
    }

    public String getMsg() {
        return msg;
    }

    public void setMsg(String msg) {
        this.msg = msg;
    }

    public T getData() {
        return data;
    }

    public void setData(T data) {
        this.data = data;
    }
}
