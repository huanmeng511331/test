package com.antdigital.todo.task.model.vo;

/**
 * 待办事项展示对象（创建结果回显）。
 */
public class TodoTaskVO {

    /** 待办记录 ID（字符串形式，避免前端精度丢失）。 */
    private String id;

    /** 事项名称。 */
    private String taskName;

    /** 事项描述。 */
    private String taskDesc;

    /** 状态码，创建后固定为 0。 */
    private Integer status;

    /** 创建人用户 ID。 */
    private String creatorId;

    /** 创建人显示名。 */
    private String creatorName;

    /** 租户 ID。 */
    private String tenantId;

    /** 创建时间，格式 {@code yyyy-MM-dd HH:mm:ss}。 */
    private String gmtCreate;

    public String getId() {
        return id;
    }

    public void setId(String id) {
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

    public String getGmtCreate() {
        return gmtCreate;
    }

    public void setGmtCreate(String gmtCreate) {
        this.gmtCreate = gmtCreate;
    }

    @Override
    public String toString() {
        return "TodoTaskVO{id='" + id + "', taskName='" + taskName + "', status=" + status
                + ", creatorId='" + creatorId + "', tenantId='" + tenantId + "', gmtCreate='" + gmtCreate + "'}";
    }
}
