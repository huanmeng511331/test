CREATE TABLE IF NOT EXISTS todo_item (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户标识',
    creator_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建人标识',
    name VARCHAR(100) NOT NULL DEFAULT '' COMMENT '事项名称',
    description VARCHAR(500) NOT NULL DEFAULT '' COMMENT '事项描述',
    request_id VARCHAR(64) NULL DEFAULT NULL COMMENT '客户端幂等请求标识，为空表示未传',
    status TINYINT NOT NULL DEFAULT 0 COMMENT '事项状态：0=待处理',
    is_deleted TINYINT NOT NULL DEFAULT 0 COMMENT '逻辑删除标识：0=未删除，1=已删除',
    version INT NOT NULL DEFAULT 0 COMMENT '乐观锁版本号（预留）',
    gmt_create DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY pk_todo_item (id),
    KEY idx_todo_item_tenant_creator (tenant_id, creator_id, gmt_create),
    KEY idx_todo_item_tenant_name (tenant_id, name),
    UNIQUE KEY uk_todo_item_tenant_creator_request (tenant_id, creator_id, request_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '待办事项表';
