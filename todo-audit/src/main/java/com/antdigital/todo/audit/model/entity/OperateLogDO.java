package com.antdigital.todo.audit.model.entity;

import java.time.LocalDateTime;

/**
 * 操作日志数据对象，对应表 {@code biz_operate_log}。
 */
public class OperateLogDO {

    /** 自增主键。 */
    private Long id;

    /** 业务类型码。 */
    private String bizType;

    /** 业务主键。 */
    private String bizId;

    /** 操作类型码。 */
    private String operateType;

    /** 操作人用户 ID。 */
    private String operatorId;

    /** 操作人显示名。 */
    private String operatorName;

    /** 租户 ID。 */
    private String tenantId;

    /** 关联的请求幂等标识。 */
    private String requestId;

    /** 操作结果：1 成功、0 失败。 */
    private Integer operateResult;

    /** 操作详情摘要（JSON 文本）。 */
    private String detail;

    /** 客户端 IP。 */
    private String clientIp;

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

    public String getBizType() {
        return bizType;
    }

    public void setBizType(String bizType) {
        this.bizType = bizType;
    }

    public String getBizId() {
        return bizId;
    }

    public void setBizId(String bizId) {
        this.bizId = bizId;
    }

    public String getOperateType() {
        return operateType;
    }

    public void setOperateType(String operateType) {
        this.operateType = operateType;
    }

    public String getOperatorId() {
        return operatorId;
    }

    public void setOperatorId(String operatorId) {
        this.operatorId = operatorId;
    }

    public String getOperatorName() {
        return operatorName;
    }

    public void setOperatorName(String operatorName) {
        this.operatorName = operatorName;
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

    public Integer getOperateResult() {
        return operateResult;
    }

    public void setOperateResult(Integer operateResult) {
        this.operateResult = operateResult;
    }

    public String getDetail() {
        return detail;
    }

    public void setDetail(String detail) {
        this.detail = detail;
    }

    public String getClientIp() {
        return clientIp;
    }

    public void setClientIp(String clientIp) {
        this.clientIp = clientIp;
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
        return "OperateLogDO{id=" + id + ", bizType='" + bizType + "', bizId='" + bizId + "', operateType='"
                + operateType + "', operatorId='" + operatorId + "', tenantId='" + tenantId
                + "', operateResult=" + operateResult + '}';
    }
}
