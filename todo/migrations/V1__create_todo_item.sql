CREATE TABLE todo_item (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    tenant_id BIGINT NOT NULL DEFAULT 0 COMMENT '租户ID',
    title VARCHAR(128) NOT NULL DEFAULT '' COMMENT '待办事项名称',
    description VARCHAR(1024) NOT NULL DEFAULT '' COMMENT '待办事项描述',
    creator_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建人标识',
    status TINYINT NOT NULL DEFAULT 0 COMMENT '待办状态：0-待处理，1-已完成，2-已取消',
    is_deleted TINYINT NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0-未删除，1-已删除',
    request_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '客户端请求追踪ID',
    gmt_create DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间',
    CONSTRAINT pk_todo_item PRIMARY KEY (id),
    KEY idx_todo_tenant (tenant_id),
    KEY idx_todo_creator (creator_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项表';
