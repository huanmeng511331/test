CREATE TABLE IF NOT EXISTS todo_item (
    id            BIGINT       NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    tenant_id     BIGINT       NOT NULL DEFAULT 0 COMMENT '租户ID，来自登录态',
    request_id    VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '客户端幂等请求标识',
    title         VARCHAR(100) NOT NULL DEFAULT '' COMMENT '待办事项名称',
    description   VARCHAR(500) NOT NULL DEFAULT '' COMMENT '待办事项描述',
    status        TINYINT      NOT NULL DEFAULT 0 COMMENT '状态：0=待办，1=已完成，2=已取消',
    create_by     VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '创建人ID，来自登录态',
    is_deleted    TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除：0=未删除，1=已删除',
    gmt_create    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_todo_item_tenant_req (tenant_id, request_id),
    KEY idx_todo_item_tenant_status (tenant_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项记录';
