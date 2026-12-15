CREATE TABLE IF NOT EXISTS todo_item (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    tenant_id BIGINT NOT NULL DEFAULT 0 COMMENT '租户ID',
    user_id BIGINT NOT NULL DEFAULT 0 COMMENT '创建人用户ID',
    item_name VARCHAR(100) NOT NULL DEFAULT '' COMMENT '事项名称',
    item_desc VARCHAR(1000) NULL DEFAULT NULL COMMENT '事项描述',
    status TINYINT NOT NULL DEFAULT 0 COMMENT '状态：0=待办',
    is_deleted TINYINT NOT NULL DEFAULT 0 COMMENT '逻辑删除标识：0=未删除，1=已删除',
    gmt_create DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    CONSTRAINT pk_todo_item PRIMARY KEY (id),
    KEY idx_todo_item_tenant_user (tenant_id, user_id, gmt_create),
    KEY idx_todo_item_tenant_id (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项';
