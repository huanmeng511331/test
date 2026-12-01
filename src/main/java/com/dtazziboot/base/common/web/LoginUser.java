package com.dtazziboot.base.common.web;

import lombok.Getter;
import lombok.RequiredArgsConstructor;

/**
 * 登录用户上下文信息（由 oneapi 网关注入请求头，拦截器解析后存放）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Getter
@RequiredArgsConstructor
public class LoginUser {

    /**
     * 租户ID
     */
    private final Long tenantId;

    /**
     * 用户ID（底座登录账号）
     */
    private final Long userId;
}
