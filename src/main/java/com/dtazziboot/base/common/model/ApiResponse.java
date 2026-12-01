package com.dtazziboot.base.common.model;

import com.dtazziboot.base.common.constant.CommonConstants;
import com.dtazziboot.base.common.exception.ErrorCode;
import lombok.Data;

/**
 * oneapi 统一出参结构：{code, msg, data}，成功 code=OK（系分 5.1 全局约定）
 *
 * @author AiWork
 * @date 2026/12/01
 *
 * @param <T> 业务数据类型
 */
@Data
public class ApiResponse<T> {

    /**
     * 结果code："OK" 或错误码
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
     * 构建成功响应
     *
     * @param data 业务数据
     * @param <T>  业务数据类型
     * @return 成功响应
     */
    public static <T> ApiResponse<T> ok(T data) {
        ApiResponse<T> response = new ApiResponse<>();
        response.code = CommonConstants.CODE_OK;
        response.msg = CommonConstants.MSG_SUCCESS;
        response.data = data;
        return response;
    }

    /**
     * 构建失败响应
     *
     * @param errorCode 错误码定义
     * @param <T>       业务数据类型
     * @return 失败响应
     */
    public static <T> ApiResponse<T> error(ErrorCode errorCode) {
        return error(errorCode.getCode(), errorCode.getMessage());
    }

    /**
     * 构建失败响应
     *
     * @param code 错误码
     * @param msg  提示信息
     * @param <T>  业务数据类型
     * @return 失败响应
     */
    public static <T> ApiResponse<T> error(String code, String msg) {
        ApiResponse<T> response = new ApiResponse<>();
        response.code = code;
        response.msg = msg;
        return response;
    }
}
