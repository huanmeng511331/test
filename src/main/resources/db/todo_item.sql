-- ---------------------------------------------------------------------------
-- 待办事项表（系分 5.1.1.1）
-- 说明：本期仅新增待办事项，单表存储；tenant_id 为租户隔离与后续分片键。
-- ---------------------------------------------------------------------------
CREATE TABLE `todo_item`
(
    `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    `tenant_id`    VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '租户标识，来源登录态',
    `request_id`   VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '客户端幂等键（UUID）',
    `item_name`    VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '事项名称，去首尾空格后存储',
    `description`  VARCHAR(1024)   NOT NULL DEFAULT '' COMMENT '事项描述，可为空串',
    `creator`      VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '创建人工号/用户 ID，来源登录态',
    `is_deleted`   TINYINT         NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0-未删除，1-已删除',
    `gmt_create`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `gmt_modified` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '最后修改时间，代码维护',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_todo_item_tenant_req` (`tenant_id`, `request_id`),
    KEY `idx_todo_item_tenant_creator` (`tenant_id`, `creator`, `gmt_create`)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4 COMMENT ='待办事项表';
