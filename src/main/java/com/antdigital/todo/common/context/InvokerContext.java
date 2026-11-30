package com.antdigital.todo.common.context;

/**
 * 调用者上下文：租户与创建人，均来自登录态。
 *
 * @param tenantId 租户标识，不允许为空白
 * @param creator  创建人工号/用户 ID，不允许为空白
 * @author AiWork
 */
public record InvokerContext(String tenantId, String creator) {

    public InvokerContext {
        if (tenantId == null || tenantId.isBlank()) {
            throw new IllegalArgumentException("tenantId must not be blank");
        }
        if (creator == null || creator.isBlank()) {
            throw new IllegalArgumentException("creator must not be blank");
        }
    }
}
