package com.dtazziboot.base.common.exception;

/**
 * 错误码契约：模块错误码格式 {MODULE}_{SEQ}（如 TODO_001），见系分 5.1 全局约定
 *
 * @author AiWork
 * @date 2026/12/01
 */
public interface ErrorCode {

    /**
     * 错误码
     *
     * @return 错误码字符串
     */
    String getCode();

    /**
     * 用户可读提示信息（错误码本身不直接透出给用户）
     *
     * @return 提示信息
     */
    String getMessage();
}
