package com.dtazziboot.todo.common.model;

import com.dtazziboot.todo.common.constant.ErrorCode;

/**
 * 统一响应体 {@code {code, msg, data}}
 *
 * @param <T> 业务数据类型
 * @author AiWork
 * @date 2026/12/14
 */
public class ApiResponse<T> {

    /**
     * 业务码
     */
    private String code;

    /**
     * 提示信息
     */
    private String msg;

    /**
     * 业务数据
     */
    private T data;

    /**
     * 无参构造（序列化框架使用）
     */
    public ApiResponse() {
    }

    private ApiResponse(String code, String msg, T data) {
        this.code = code;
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
    public static <T> ApiResponse<T> success(T data) {
        return new ApiResponse<>(ErrorCode.OK.getCode(), ErrorCode.OK.getMsg(), data);
    }

    /**
     * 构造失败响应
     *
     * @param errorCode 错误码
     * @param <T>       业务数据类型
     * @return 失败响应
     */
    public static <T> ApiResponse<T> fail(ErrorCode errorCode) {
        return new ApiResponse<>(errorCode.getCode(), errorCode.getMsg(), null);
    }

    /**
     * 获取业务码
     *
     * @return 业务码
     */
    public String getCode() {
        return code;
    }

    /**
     * 设置业务码
     *
     * @param code 业务码
     */
    public void setCode(String code) {
        this.code = code;
    }

    /**
     * 获取提示信息
     *
     * @return 提示信息
     */
    public String getMsg() {
        return msg;
    }

    /**
     * 设置提示信息
     *
     * @param msg 提示信息
     */
    public void setMsg(String msg) {
        this.msg = msg;
    }

    /**
     * 获取业务数据
     *
     * @return 业务数据
     */
    public T getData() {
        return data;
    }

    /**
     * 设置业务数据
     *
     * @param data 业务数据
     */
    public void setData(T data) {
        this.data = data;
    }

    @Override
    public String toString() {
        return "ApiResponse{code='" + code + "', msg='" + msg + "', data=" + data + '}';
    }
}
