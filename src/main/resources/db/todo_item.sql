-- ----------------------------------------------------------------------------
-- 待办事项表（底座变更：帮助用户记录日常待办事项，最小闭环仅创建）
-- 依据系分 5.1.1.1 todo_item 表结构设计：无外键/存储过程/触发器/视图，utf8mb4
-- ----------------------------------------------------------------------------
CREATE TABLE `todo_item` (
    `id`           BIGINT       NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    `tenant_id`    BIGINT       NOT NULL COMMENT '租户ID，租户隔离，取自登录态',
    `creator_id`   BIGINT       NOT NULL COMMENT '创建人ID（底座登录账号），取自登录态',
    `name`         VARCHAR(64)  NOT NULL COMMENT '事项名称，trim 后 1~64 字符',
    `description`  VARCHAR(512) NOT NULL DEFAULT '' COMMENT '事项描述，选填，trim 后不超过512字符，空存空串',
    `gmt_create`   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间（服务端维护）',
    `gmt_modified` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间（服务端维护）',
    CONSTRAINT `pk_todo_item` PRIMARY KEY (`id`),
    KEY `idx_todo_item_creator` (`creator_id`, `gmt_create`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '待办事项表';
