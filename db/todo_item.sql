-- 待办事项表（系分 5.1.1.1 todo_item）
-- 规范符合性：表名/字段名全小写+下划线；必备字段 id/gmt_create/gmt_modified；单列整型自增主键；
-- 无外键/存储过程/触发器；引擎 InnoDB、字符集与库一致（utf8mb4）；时间字段使用 DATETIME（禁用 TIMESTAMP）。
-- 索引：PK pk_todo_item_id（自增主键）；IDX idx_todo_item_creator（creator_id, gmt_create，按创建人维度访问路径）。
CREATE TABLE IF NOT EXISTS `todo_item` (
    `id`          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    `title`       VARCHAR(128) NOT NULL COMMENT '事项名称；必填，去除首尾空白后 1~128 字符（F01/R01）',
    `description` VARCHAR(2048) DEFAULT NULL COMMENT '事项描述；选填，≤2048 字符（F01/R02）',
    `creator_id`  VARCHAR(64)  NOT NULL COMMENT '创建人内部用户标识；来自登录态、服务端注入（R03），不设默认值以杜绝空值写入',
    `gmt_create`  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间（服务端逻辑维护）',
    `gmt_modified` DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间（服务端逻辑维护）',
    CONSTRAINT `pk_todo_item_id` PRIMARY KEY (`id`),
    KEY `idx_todo_item_creator` (`creator_id`, `gmt_create`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '内部用户待办事项记录表（最小闭环：仅创建）';
