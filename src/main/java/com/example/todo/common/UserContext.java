package com.example.todo.common;

/**
 * 登录用户上下文，由全局拦截器注入，不信任前端传入。
 */
public record UserContext(Long tenantId, Long ownerId) {
}
