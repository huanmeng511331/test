package com.dtazziboot.todo.dao.entity;

import java.time.LocalDateTime;

/**
 * 待办事项数据对象，对应 todo_item 表
 *
 * @author AiWork
 * @date 2026/12/14
 */
public class TodoItemDO {

    /**
     * 待办 ID
     */
    private Long id;

    /**
     * 租户 ID
     */
    private Long tenantId;

    /**
     * 创建人（归属人）用户 ID
     */
    private Long ownerId;

    /**
     * 事项名称
     */
    private String title;

    /**
     * 事项描述
     */
    private String description;

    /**
     * 状态：0-待办中，1-已完成，2-已取消
     */
    private Integer status;

    /**
     * 客户端幂等键
     */
    private String requestId;

    /**
     * 乐观锁版本号
     */
    private Integer version;

    /**
     * 软删除标识：0-未删除，1-已删除
     */
    private Integer isDeleted;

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

    public String getTitle() {
        return title;
    }

    public void setTitle(String title) {
        this.title = title;
    }

    public String getDescription() {
        return description;
    }

    public void setDescription(String description) {
        this.description = description;
    }

    public Integer getStatus() {
        return status;
    }

    public void setStatus(Integer status) {
        this.status = status;
    }

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
    }

    public Integer getVersion() {
        return version;
    }

    public void setVersion(Integer version) {
        this.version = version;
    }

    public Integer getIsDeleted() {
        return isDeleted;
    }

    public void setIsDeleted(Integer isDeleted) {
        this.isDeleted = isDeleted;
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
        return "TodoItemDO{id=" + id + ", tenantId=" + tenantId + ", ownerId=" + ownerId
                + ", title='" + title + "', status=" + status + ", isDeleted=" + isDeleted
                + ", gmtCreate=" + gmtCreate + ", gmtModified=" + gmtModified + '}';
    }
}
