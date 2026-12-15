-- todo_item 待办事项表，见系分 5.1.1.1
CREATE TABLE IF NOT EXISTS todo_item (
    id BIGINT NOT NULL AUTO_INCREMENT COMMENT '自增主键',
    tenant_id BIGINT NOT NULL DEFAULT 0 COMMENT '租户标识，取自登录态',
    title VARCHAR(128) NOT NULL DEFAULT '' COMMENT '事项名称',
    description VARCHAR(1024) NOT NULL DEFAULT '' COMMENT '事项描述',
    gmt_create DATETIME NOT NULL COMMENT '创建时间',
    gmt_modified DATETIME NOT NULL COMMENT '修改时间',
    CONSTRAINT pk_todo_item PRIMARY KEY (id),
    KEY idx_todo_item_tenant_gmt (tenant_id, gmt_create)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='待办事项表';
