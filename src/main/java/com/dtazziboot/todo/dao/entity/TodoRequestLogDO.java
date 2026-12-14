package com.dtazziboot.todo.dao.entity;

import java.time.LocalDateTime;

/**
 * 幂等请求记录数据对象，对应 todo_request_log 表
 *
 * @author AiWork
 * @date 2026/12/14
 */
public class TodoRequestLogDO {

    /**
     * 记录 ID
     */
    private Long id;

    /**
     * 租户 ID
     */
    private Long tenantId;

    /**
     * 创建人用户 ID
     */
    private Long ownerId;

    /**
     * 客户端幂等键
     */
    private String requestId;

    /**
     * 首次创建成功的待办 ID
     */
    private Long itemId;

    /**
     * 创建时间
     */
    private LocalDateTime gmtCreate;

    /**
     * 修改时间
     */
    private LocalDateTime gmtModified;

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public Long getTenantId() {
        return tenantId;
    }

    public void setTenantId(Long tenantId) {
        this.tenantId = tenantId;
    }

    public Long getOwnerId() {
        return ownerId;
    }

    public void setOwnerId(Long ownerId) {
        this.ownerId = ownerId;
    }

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
    }

    public Long getItemId() {
        return itemId;
    }

    public void setItemId(Long itemId) {
        this.itemId = itemId;
    }

    public LocalDateTime getGmtCreate() {
        return gmtCreate;
    }

    public void setGmtCreate(LocalDateTime gmtCreate) {
        this.gmtCreate = gmtCreate;
    }

    public LocalDateTime getGmtModified() {
        return gmtModified;
    }

    public void setGmtModified(LocalDateTime gmtModified) {
        this.gmtModified = gmtModified;
    }

    @Override
    public String toString() {
        return "TodoRequestLogDO{id=" + id + ", tenantId=" + tenantId + ", ownerId=" + ownerId
                + ", itemId=" + itemId + '}';
    }
}
