-- 待办事项表（todo_item）
CREATE TABLE IF NOT EXISTS todo_item (
    id           BIGINT        NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    tenant_id    BIGINT        NOT NULL COMMENT '租户ID',
    owner_id     BIGINT        NOT NULL COMMENT '归属用户ID',
    title        VARCHAR(100)  NOT NULL DEFAULT '' COMMENT '事项名称',
    description  VARCHAR(1000) NOT NULL DEFAULT '' COMMENT '事项描述',
    status       TINYINT       NOT NULL DEFAULT 0 COMMENT '状态：0=待办',
    idem_key     VARCHAR(64)   NOT NULL DEFAULT '' COMMENT '创建幂等键',
    is_deleted   TINYINT       NOT NULL DEFAULT 0 COMMENT '逻辑删除：0=未删除，1=已删除',
    gmt_create   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_todo_item_tenant_owner_idem (tenant_id, owner_id, idem_key),
    KEY idx_todo_item_owner_create (tenant_id, owner_id, gmt_create)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '待办事项表';
