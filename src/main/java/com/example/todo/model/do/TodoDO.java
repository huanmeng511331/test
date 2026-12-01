package com.example.todo.model.do;

import java.time.LocalDateTime;

/**
 * 待办事项数据对象，对应表 todo_item
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoDO {

    /** 主键 */
    private Long id;

    /** 租户ID（数据隔离） */
    private String tenantId;

    /** 创建人/所属用户 */
    private String userId;

    /** 事项名称 */
    private String title;

    /** 事项描述 */
    private String description;

    /** 状态 */
    private String status;

    /** 创建时间 */
    private LocalDateTime gmtCreate;

    /** 修改时间 */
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

    public String getDescription() {
        return description;
    }

    public void setDescription(String description) {
        this.description = description;
    }

    public String getStatus() {
        return status;
    }

    public void setStatus(String status) {
        this.status = status;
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
        return "TodoDO{"
                + "id=" + id
                + ", tenantId='" + tenantId + '\''
                + ", userId='" + userId + '\''
                + ", title='" + title + '\''
                + ", status='" + status + '\''
                + ", gmtCreate=" + gmtCreate
                + ", gmtModified=" + gmtModified
                + '}';
    }
}
