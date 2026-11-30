package com.antdigital.todo.common.api;

import com.antdigital.todo.common.exception.TodoErrorEnum;

/**
 * 统一响应结构：{@code {result, msg, data}}。
 *
 * <p>{@code result = "OK"} 表示成功，失败时为错误码字符串；{@code msg} 为可读提示。</p>
 *
 * @param <T> 业务数据类型
 * @author AiWork
 */
public class ApiResult<T> {

    private final String result;

    private final String msg;

    private final T data;

    private ApiResult(String result, String msg, T data) {
        this.result = result;
        this.msg = msg;
        this.data = data;
    }

    /**
     * 构造成功响应。
     *
     * @param data 业务数据，可为 null
     * @param <T>  业务数据类型
     * @return 成功响应
     */
    public static <T> ApiResult<T> success(T data) {
        return new ApiResult<>(TodoErrorEnum.OK.getCode(), TodoErrorEnum.OK.getMessage(), data);
    }

    /**
     * 构造失败响应。
     *
     * @param result 错误码
     * @param msg    可读提示
     * @param <T>    业务数据类型
     * @return 失败响应，data 恒为 null
     */
    public static <T> ApiResult<T> failure(String result, String msg) {
        return new ApiResult<>(result, msg, null);
    }

    public String getResult() {
        return result;
    }

    public String getMsg() {
        return msg;
    }

    public T getData() {
        return data;
    }
}
