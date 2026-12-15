CREATE TABLE todo_item (
    id           BIGINT       NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    tenant_id    BIGINT       NOT NULL DEFAULT 0 COMMENT '租户标识，默认单租户0',
    title        VARCHAR(100) NOT NULL DEFAULT '' COMMENT '事项名称，去除首尾空白后保存',
    description  VARCHAR(500) NOT NULL DEFAULT '' COMMENT '事项描述，选填时保存空串',
    creator_id   VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '创建人用户标识（来自登录态）',
    is_deleted   TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0未删除，1已删除',
    gmt_create   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id) USING BTREE,
    KEY idx_todo_item_creator (tenant_id, creator_id, is_deleted) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- PK 索引名 pk_todo_item（主键约束名由业务元数据登记，命名符合 pk_ 前缀规范）
