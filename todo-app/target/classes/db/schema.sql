-- =====================================================================
-- 待办事项应用 —— 建表参考脚本
--
-- 说明：
--   1. 本脚本仅供 DBA 按变更流程在预发/生产环境执行，应用发布不自动建表；
--   2. 本期为纯新增表，不改动任何存量表，回滚发布包无需删表；
--   3. 索引命名遵循规范：pk_ 主键、uk_ 唯一索引、idx_ 普通索引；
--   4. 字符集 utf8mb4 以支持 emoji 四字节字符；gmt_create/gmt_modified 由应用层维护。
-- =====================================================================

CREATE TABLE IF NOT EXISTS `biz_todo_task`
(
    `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '系统自增主键，对外以字符串返回',
    `task_name`    VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '事项名称，去首尾空白后 1-128 字符',
    `task_desc`    VARCHAR(1024)   NOT NULL DEFAULT '' COMMENT '事项描述，纯文本，未填写时为空串',
    `status`       TINYINT         NOT NULL DEFAULT 0 COMMENT '待办状态：0-待处理，1-已完成，2-已取消',
    `creator_id`   VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '创建人用户 ID，取自登录态',
    `creator_name` VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '创建人显示名，冗余存储',
    `tenant_id`    VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '租户 ID，取自登录态',
    `request_id`   VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '请求幂等标识，客户端传入或服务端生成',
    `is_deleted`   TINYINT         NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0-未删除，1-已删除',
    `gmt_create`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间，由应用层维护',
    `gmt_modified` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间，由应用层维护',
    CONSTRAINT `pk_biz_todo_task` PRIMARY KEY (`id`),
    UNIQUE KEY `uk_biz_todo_task_req` (`creator_id`, `request_id`)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_general_ci COMMENT ='待办事项表';

CREATE TABLE IF NOT EXISTS `biz_operate_log`
(
    `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    `biz_type`       VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '业务类型码，本期固定 TODO_TASK',
    `biz_id`         VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '业务主键',
    `operate_type`   VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '操作类型码，本期固定 CREATE',
    `operator_id`    VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '操作人用户 ID',
    `operator_name`  VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '操作人显示名，冗余存储',
    `tenant_id`      VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '租户 ID',
    `request_id`     VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '关联请求幂等标识',
    `operate_result` TINYINT         NOT NULL DEFAULT 1 COMMENT '操作结果：1-成功，0-失败',
    `detail`         VARCHAR(2048)   NOT NULL DEFAULT '' COMMENT '操作详情摘要（JSON 文本），超长截断',
    `client_ip`      VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '客户端 IP',
    `is_deleted`     TINYINT         NOT NULL DEFAULT 0 COMMENT '逻辑删除标记，审计数据固定 0',
    `gmt_create`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间，由应用层维护',
    `gmt_modified`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '修改时间，由应用层维护',
    CONSTRAINT `pk_biz_operate_log` PRIMARY KEY (`id`),
    KEY `idx_biz_operate_log_biz` (`biz_id`, `biz_type`),
    KEY `idx_biz_operate_log_opt` (`tenant_id`, `operator_id`, `gmt_create`)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_general_ci COMMENT ='操作日志表';
