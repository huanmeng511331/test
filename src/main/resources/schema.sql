CREATE TABLE IF NOT EXISTS todo_item (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    tenant_id VARCHAR(64) NOT NULL COMMENT '租户ID（数据隔离）',
    user_id VARCHAR(64) NOT NULL COMMENT '创建人/所属用户',
    title VARCHAR(100) NOT NULL COMMENT '事项名称',
    description VARCHAR(1000) NULL COMMENT '事项描述',
    status VARCHAR(16) NOT NULL DEFAULT 'PENDING' COMMENT '状态：PENDING-未完成，DONE-已完成（预留）',
    gmt_create DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    KEY idx_todo_item_tenant_user (tenant_id, user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项表';
