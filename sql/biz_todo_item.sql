-- 待办事项表，对应系分 5.1.1.1 biz_todo_item
CREATE TABLE IF NOT EXISTS `biz_todo_item` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
  `tenant_id` VARCHAR(32) NOT NULL DEFAULT 'default' COMMENT '租户标识，内部场景默认 default',
  `user_id` VARCHAR(64) NOT NULL COMMENT '创建人标识，取自登录态',
  `item_name` VARCHAR(100) NOT NULL COMMENT '待办事项名称',
  `description` VARCHAR(1000) NOT NULL DEFAULT '' COMMENT '待办事项描述',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '待办状态：0-待办，1-已完成',
  `client_request_id` VARCHAR(64) NOT NULL COMMENT '幂等键，调用方生成的请求唯一标识',
  `is_deleted` TINYINT NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0-未删除，1-已删除',
  `gmt_create` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_biz_todo_item_user_req` (`tenant_id`, `user_id`, `client_request_id`),
  KEY `idx_biz_todo_item_user_time` (`tenant_id`, `user_id`, `gmt_create`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='待办事项表';
