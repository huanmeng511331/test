package com.antdigital.todo.todo.model.entity;

import java.time.LocalDateTime;

/**
 * 待办事项数据对象，对应表 {@code todo_item}。
 *
 * @author AiWork
 */
public class TodoItemDO {

    private Long id;

    private String tenantId;

    private String requestId;

    private String itemName;

    private String description;

    private String creator;

    private Integer deleted;

    private LocalDateTime gmtCreate;

    private LocalDateTime gmtModified;

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public String getTenantId() {
        return tenantId;
    }

    public void setTenantId(String tenantId) {
        this.tenantId = tenantId;
    }

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
    }

    public String getItemName() {
        return itemName;
    }

    public void setItemName(String itemName) {
        this.itemName = itemName;
    }

    public String getDescription() {
        return description;
    }

    public void setDescription(String description) {
        this.description = description;
    }

    public String getCreator() {
        return creator;
    }

    public void setCreator(String creator) {
        this.creator = creator;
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

    /**
     * 日志用字符串：不输出事项描述原文。
     *
     * @return 关键字段摘要
     */
    @Override
    public String toString() {
        return "TodoItemDO{id=" + id
                + ", tenantId='" + tenantId + '\''
                + ", requestId='" + requestId + '\''
                + ", itemNameLength=" + (itemName == null ? 0 : itemName.length())
                + ", creator='" + creator + '\''
                + ", deleted=" + deleted
                + ", gmtCreate=" + gmtCreate
                + ", gmtModified=" + gmtModified
                + '}';
    }
}
