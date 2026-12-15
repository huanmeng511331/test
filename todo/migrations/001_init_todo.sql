CREATE TABLE IF NOT EXISTS todo_task (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    tenant_id BIGINT NOT NULL DEFAULT 0 COMMENT '租户ID',
    user_id BIGINT NOT NULL DEFAULT 0 COMMENT '归属用户ID',
    task_title VARCHAR(128) NOT NULL DEFAULT '' COMMENT '事项名称',
    task_desc VARCHAR(1024) NOT NULL DEFAULT '' COMMENT '事项描述',
    status TINYINT NOT NULL DEFAULT 0 COMMENT '状态：0-待完成',
    request_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建请求幂等键',
    is_deleted TINYINT NOT NULL DEFAULT 0 COMMENT '逻辑删除标识：0-未删除',
    gmt_create DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_todo_task_user_request (tenant_id, user_id, request_id),
    KEY idx_todo_task_user_create (tenant_id, user_id, gmt_create)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项表';

CREATE TABLE IF NOT EXISTS todo_idempotent (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    tenant_id BIGINT NOT NULL DEFAULT 0 COMMENT '租户ID',
    user_id BIGINT NOT NULL DEFAULT 0 COMMENT '用户ID',
    request_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '幂等键',
    task_id BIGINT NOT NULL DEFAULT 0 COMMENT '幂等键对应的待办事项ID',
    gmt_create DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_todo_idempotent_user_request (tenant_id, user_id, request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='创建幂等记录表';
