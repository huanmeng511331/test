-- 待办事项表：新增待办事项（F01）持久化表结构
CREATE TABLE IF NOT EXISTS todo_item (
    id           BIGINT        NOT NULL AUTO_INCREMENT COMMENT '待办事项主键',
    tenant_id    BIGINT        NOT NULL DEFAULT 0 COMMENT '租户标识，用于租户隔离',
    user_id      BIGINT        NOT NULL DEFAULT 0 COMMENT '创建人用户标识，来自登录态',
    title        VARCHAR(128)  NOT NULL DEFAULT '' COMMENT '事项名称',
    description  VARCHAR(1000) NOT NULL DEFAULT '' COMMENT '事项描述，选填时为空串',
    is_deleted   TINYINT       NOT NULL DEFAULT 0 COMMENT '逻辑删除标志，0 未删除，1 已删除',
    gmt_create   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    CONSTRAINT pk_todo_item PRIMARY KEY (id),
    KEY idx_todo_item_tenant_user (tenant_id, user_id, gmt_create)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项表';
