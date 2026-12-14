-- =============================================================
-- 待办事项服务 DDL（系分 5.2.1）
-- 字符集跟随库默认（utf8mb4），不使用外键/enum/timestamp
-- =============================================================

CREATE TABLE IF NOT EXISTS todo_item (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '待办ID',
    tenant_id    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '租户ID',
    owner_id     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人（归属人）用户ID',
    title        VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '事项名称',
    description  VARCHAR(1024)   NOT NULL DEFAULT '' COMMENT '事项描述，可为空串',
    status       TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0-待办中，1-已完成，2-已取消',
    request_id   VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '客户端幂等键，未传为空串',
    version      INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '乐观锁版本号',
    is_deleted   TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '软删除标识：0-未删除，1-已删除',
    gmt_create   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    KEY idx_todo_owner_ctime (tenant_id, owner_id, gmt_create)
) ENGINE = InnoDB COMMENT ='待办事项表';

CREATE TABLE IF NOT EXISTS todo_request_log (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录ID',
    tenant_id    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '租户ID',
    owner_id     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人用户ID',
    request_id   VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '客户端幂等键',
    item_id      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '首次创建成功的待办ID',
    gmt_create   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_todo_request_log_req (tenant_id, owner_id, request_id)
) ENGINE = InnoDB COMMENT ='幂等请求记录表';
