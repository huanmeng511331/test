package com.example.todo.common.context;

/**
 * 登录上下文，由统一认证拦截器在请求进入业务逻辑前填充
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class LoginContext {

    /** 租户ID */
    private String tenantId;

    /** 用户ID */
    private String userId;

    public String getTenantId() {
        return tenantId;
    }

    public void setTenantId(String tenantId) {
        this.tenantId = tenantId;
    }

    public String getUserId() {
        return userId;
    }

    public void setUserId(String userId) {
        this.userId = userId;
    }
}
