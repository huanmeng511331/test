package com.dtazziboot.todo.support.common;

/**
 * 统一响应结构：{result, msg, data}
 *
 * @param <T> 业务数据类型
 * @author AiWork
 * @date 2026/12/01
 */
public class Result<T> {

    /**
     * 成功结果码
     */
    public static final String SUCCESS_CODE = "OK";

    /**
     * 成功结果描述
     */
    public static final String SUCCESS_MSG = "SUCCESS";

    /**
     * 结果码，成功 OK，失败 {MODULE}_{SEQ}
     */
    private String result;

    /**
     * 结果描述
     */
    private String msg;

    /**
     * 业务数据，失败为 null
     */
    private T data;

    public Result() {
    }

    public Result(String result, String msg, T data) {
        this.result = result;
        this.msg = msg;
        this.data = data;
    }

    /**
     * 构造成功响应
     *
     * @param data 业务数据
     * @param <T>  业务数据类型
     * @return 成功响应
     */
    public static <T> Result<T> success(T data) {
        return new Result<>(SUCCESS_CODE, SUCCESS_MSG, data);
    }

    /**
     * 构造失败响应
     *
     * @param code 错误码
     * @param msg  可读提示
     * @param <T>  业务数据类型
     * @return 失败响应（data 为 null）
     */
    public static <T> Result<T> failure(String code, String msg) {
        return new Result<>(code, msg, null);
    }

    public String getResult() {
        return result;
    }

    public void setResult(String result) {
        this.result = result;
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

    @Override
    public String toString() {
        return "Result{result='" + result + "', msg='" + msg + "'}";
    }
}
