package com.antdigital.todo.common.api;

/**
 * 统一出参结构。
 *
 * @param <T> 业务数据类型
 */
public class ApiResponse<T> {

    /** 结果码，成功固定为 {@code OK}。 */
    private String code;

    /** 面向用户的中文提示，成功固定为 {@code SUCCESS}。 */
    private String msg;

    /** 业务数据，失败时为 {@code null}。 */
    private T data;

    /**
     * 反序列化与框架实例化使用的无参构造器。
     */
    public ApiResponse() {
    }

    private ApiResponse(String code, String msg, T data) {
        this.code = code;
        this.msg = msg;
        this.data = data;
    }

    /**
     * 构造成功响应。
     *
     * @param data 业务数据
     * @param <T>  业务数据类型
     * @return 成功响应
     */
    public static <T> ApiResponse<T> ok(T data) {
        return new ApiResponse<>(ResultCodeEnum.OK.getCode(), ResultCodeEnum.OK.getMessage(), data);
    }

    /**
     * 构造失败响应。
     *
     * @param resultCode 结果码
     * @param <T>        业务数据类型
     * @return 失败响应，业务数据为 {@code null}
     */
    public static <T> ApiResponse<T> error(ResultCodeEnum resultCode) {
        return new ApiResponse<>(resultCode.getCode(), resultCode.getMessage(), null);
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

    @Override
    public String toString() {
        return "ApiResponse{code='" + code + "', msg='" + msg + "', data=" + data + '}';
    }
}
