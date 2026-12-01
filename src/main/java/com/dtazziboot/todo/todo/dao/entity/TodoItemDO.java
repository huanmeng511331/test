package com.dtazziboot.todo.todo.dao.entity;

import java.time.LocalDateTime;

/**
 * 待办事项数据对象，对应表 todo_item
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoItemDO {

    /**
     * 系统自增主键
     */
    private Long id;

    /**
     * 业务主键（雪花生成）
     */
    private Long itemId;

    /**
     * 租户标识
     */
    private Long tenantId;

    /**
     * 创建人
     */
    private String userId;

    /**
     * 事项名称
     */
    private String title;

    /**
     * 事项描述
     */
    private String content;

    /**
     * 状态
     */
    private Integer status;

    /**
     * 优先级
     */
    private Integer priority;

    /**
     * 截止时间（预留）
     */
    private LocalDateTime dueTime;

    /**
     * 幂等键
     */
    private String requestId;

    /**
     * 逻辑删除标识：0-未删除 1-已删除
     */
    private Integer deleted;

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

    public Long getItemId() {
        return itemId;
    }

    public void setItemId(Long itemId) {
        this.itemId = itemId;
    }

    public Long getTenantId() {
        return tenantId;
    }

    public void setTenantId(Long tenantId) {
        this.tenantId = tenantId;
    }

    public String getUserId() {
        return userId;
    }

    public void setUserId(String userId) {
        this.userId = userId;
    }

    public String getTitle() {
        return title;
    }

    public void setTitle(String title) {
        this.title = title;
    }

    public String getContent() {
        return content;
    }

    public void setContent(String content) {
        this.content = content;
    }

    public Integer getStatus() {
        return status;
    }

    public void setStatus(Integer status) {
        this.status = status;
    }

    public Integer getPriority() {
        return priority;
    }

    public void setPriority(Integer priority) {
        this.priority = priority;
    }

    public LocalDateTime getDueTime() {
        return dueTime;
    }

    public void setDueTime(LocalDateTime dueTime) {
        this.dueTime = dueTime;
    }

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
    }

    public Integer getDeleted() {
        return deleted;
    }

    public void setDeleted(Integer deleted) {
        this.deleted = deleted;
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
        return "TodoItemDO{id=" + id + ", itemId=" + itemId + ", tenantId=" + tenantId
                + ", userId='" + userId + "', status=" + status + ", priority=" + priority
                + ", requestId='" + requestId + "', gmtCreate=" + gmtCreate + '}';
    }
}
