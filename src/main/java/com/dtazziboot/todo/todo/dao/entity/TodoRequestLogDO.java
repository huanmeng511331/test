package com.dtazziboot.todo.todo.dao.entity;

import java.time.LocalDateTime;

/**
 * 创建请求幂等记录数据对象，对应表 todo_request_log
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoRequestLogDO {

    /**
     * 系统自增主键
     */
    private Long id;

    /**
     * 租户标识
     */
    private Long tenantId;

    /**
     * 请求发起用户
     */
    private String userId;

    /**
     * 幂等键
     */
    private String requestId;

    /**
     * 幂等业务类型
     */
    private String bizType;

    /**
     * 关联生成的待办业务主键
     */
    private Long itemId;

    /**
     * 处理状态：1-处理中 2-成功 3-失败
     */
    private Integer procStatus;

    /**
     * 失败错误码
     */
    private String failCode;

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

    public String getBizType() {
        return bizType;
    }

    public void setBizType(String bizType) {
        this.bizType = bizType;
    }

    public Long getItemId() {
        return itemId;
    }

    public void setItemId(Long itemId) {
        this.itemId = itemId;
    }

    public Integer getProcStatus() {
        return procStatus;
    }

    public void setProcStatus(Integer procStatus) {
        this.procStatus = procStatus;
    }

    public String getFailCode() {
        return failCode;
    }

    public void setFailCode(String failCode) {
        this.failCode = failCode;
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
        return "TodoRequestLogDO{tenantId=" + tenantId + ", userId='" + userId
                + "', requestId='" + requestId + "', bizType='" + bizType
                + "', itemId=" + itemId + ", procStatus=" + procStatus
                + ", failCode='" + failCode + "'}";
    }
}
