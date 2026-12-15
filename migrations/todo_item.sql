CREATE TABLE IF NOT EXISTS todo_item (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    tenant_id BIGINT NOT NULL DEFAULT 0 COMMENT '租户ID',
    item_name VARCHAR(64) NOT NULL DEFAULT '' COMMENT '事项名称，1~64字符',
    item_desc VARCHAR(512) NOT NULL DEFAULT '' COMMENT '事项描述，0~512字符',
    creator_id VARCHAR(32) NOT NULL DEFAULT '' COMMENT '创建人工号',
    is_deleted TINYINT NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0-未删除，1-已删除',
    gmt_create DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    KEY idx_todo_item_tenant_creator_gmt_create (tenant_id, creator_id, gmt_create)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项';
