package com.dtazziboot.todo.auth;

/**
 * 登录用户上下文身份（来自统一登录拦截器）。
 */
public class LoginUser {

    private final String tenantId;
    private final String creatorId;

    public LoginUser(String tenantId, String creatorId) {
        this.tenantId = tenantId;
        this.creatorId = creatorId;
    }

    public String getTenantId() {
        return tenantId;
    }

    public String getCreatorId() {
        return creatorId;
    }
}
