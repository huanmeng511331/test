package com.antdigital.todo.audit.model.cmd;

/**
 * 操作日志写入命令（通用命令对象，不依赖任何业务模块的领域模型）。
 */
public class OperateLogCmd {

    /** 业务类型码，本期固定 {@code TODO_TASK}。 */
    private String bizType;

    /** 业务主键。 */
    private String bizId;

    /** 操作类型码，本期固定 {@code CREATE}。 */
    private String operateType;

    /** 操作人 ID。 */
    private String operatorId;

    /** 操作人显示名。 */
    private String operatorName;

    /** 租户 ID。 */
    private String tenantId;

    /** 关联的请求幂等标识。 */
    private String requestId;

    /** 操作结果：1 成功、0 失败。 */
    private Integer operateResult;

    /** 操作详情摘要对象，序列化后截断存储；不得包含敏感字段。 */
    private Object detail;

    /** 客户端 IP。 */
    private String clientIp;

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

    public Object getDetail() {
        return detail;
    }

    public void setDetail(Object detail) {
        this.detail = detail;
    }

    public String getClientIp() {
        return clientIp;
    }

    public void setClientIp(String clientIp) {
        this.clientIp = clientIp;
    }

    @Override
    public String toString() {
        return "OperateLogCmd{bizType='" + bizType + "', bizId='" + bizId + "', operateType='" + operateType
                + "', operatorId='" + operatorId + "', tenantId='" + tenantId + "', operateResult=" + operateResult
                + '}';
    }
}
