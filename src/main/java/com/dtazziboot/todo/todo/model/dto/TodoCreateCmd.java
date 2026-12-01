package com.dtazziboot.todo.todo.model.dto;

/**
 * 创建待办领域指令，已完成入参绑定与身份绑定
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoCreateCmd {

    /**
     * 租户标识（来自登录态）
     */
    private Long tenantId;

    /**
     * 创建人（来自登录态）
     */
    private String userId;

    /**
     * 幂等键
     */
    private String requestId;

    /**
     * 事项名称（原始入参）
     */
    private String title;

    /**
     * 事项描述（原始入参）
     */
    private String content;

    /**
     * 优先级
     */
    private Integer priority;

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

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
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

    public Integer getPriority() {
        return priority;
    }

    public void setPriority(Integer priority) {
        this.priority = priority;
    }

    @Override
    public String toString() {
        return "TodoCreateCmd{tenantId=" + tenantId + ", userId='" + userId
                + "', requestId='" + requestId + "', priority=" + priority + '}';
    }
}
