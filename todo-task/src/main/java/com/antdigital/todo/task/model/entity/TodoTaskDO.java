package com.antdigital.todo.task.model.entity;

import java.time.LocalDateTime;

/**
 * 待办事项数据对象，对应表 {@code biz_todo_task}。
 */
public class TodoTaskDO {

    /** 自增主键。 */
    private Long id;

    /** 事项名称。 */
    private String taskName;

    /** 事项描述。 */
    private String taskDesc;

    /** 待办状态。 */
    private Integer status;

    /** 创建人用户 ID。 */
    private String creatorId;

    /** 创建人显示名。 */
    private String creatorName;

    /** 租户 ID。 */
    private String tenantId;

    /** 请求幂等标识。 */
    private String requestId;

    /** 逻辑删除标记：0 未删除。 */
    private Integer deleted;

    /** 创建时间。 */
    private LocalDateTime gmtCreate;

    /** 修改时间。 */
    private LocalDateTime gmtModified;

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public String getTaskName() {
        return taskName;
    }

    public void setTaskName(String taskName) {
        this.taskName = taskName;
    }

    public String getTaskDesc() {
        return taskDesc;
    }

    public void setTaskDesc(String taskDesc) {
        this.taskDesc = taskDesc;
    }

    public Integer getStatus() {
        return status;
    }

    public void setStatus(Integer status) {
        this.status = status;
    }

    public String getCreatorId() {
        return creatorId;
    }

    public void setCreatorId(String creatorId) {
        this.creatorId = creatorId;
    }

    public String getCreatorName() {
        return creatorName;
    }

    public void setCreatorName(String creatorName) {
        this.creatorName = creatorName;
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
        return "TodoTaskDO{id=" + id + ", taskName='" + taskName + "', status=" + status
                + ", creatorId='" + creatorId + "', tenantId='" + tenantId + "', requestId='" + requestId + "'}";
    }
}
