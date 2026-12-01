-- 待办事项记录应用初始化脚本（仅新增表，无存量变更）

-- 待办事项表
CREATE TABLE IF NOT EXISTS todo_item (
    id           BIGINT       NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    item_id      BIGINT       NOT NULL COMMENT '业务主键，应用侧雪花算法生成',
    tenant_id    BIGINT       NOT NULL DEFAULT 0 COMMENT '租户标识，单租户部署恒为 0',
    user_id      VARCHAR(64)  NOT NULL COMMENT '创建人（内部用户唯一标识），来自登录态',
    title        VARCHAR(200) NOT NULL COMMENT '事项名称（业务上限100字符）',
    content      VARCHAR(4000) NOT NULL DEFAULT '' COMMENT '事项描述（业务上限1000字符）',
    status       TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-待处理 2-已完成 3-已取消',
    priority     TINYINT      NOT NULL DEFAULT 2 COMMENT '优先级：1-高 2-中 3-低',
    due_time     DATETIME     NULL DEFAULT NULL COMMENT '截止时间，本期恒为 NULL（预留）',
    request_id   VARCHAR(64)  NOT NULL COMMENT '幂等键',
    is_deleted   TINYINT      NOT NULL DEFAULT 0 COMMENT '逻辑删除标识：0-未删除 1-已删除',
    gmt_create   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_todo_item_item_id (item_id),
    UNIQUE KEY uk_todo_item_request (tenant_id, user_id, request_id),
    KEY idx_todo_item_user (tenant_id, user_id, gmt_create)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '待办事项表';

-- 创建请求幂等记录表
CREATE TABLE IF NOT EXISTS todo_request_log (
    id           BIGINT      NOT NULL AUTO_INCREMENT COMMENT '系统自增主键',
    tenant_id    BIGINT      NOT NULL DEFAULT 0 COMMENT '租户标识',
    user_id      VARCHAR(64) NOT NULL COMMENT '请求发起用户',
    request_id   VARCHAR(64) NOT NULL COMMENT '幂等键',
    biz_type     VARCHAR(32) NOT NULL DEFAULT 'TODO_CREATE' COMMENT '幂等业务类型',
    item_id      BIGINT      NOT NULL DEFAULT 0 COMMENT '关联生成的待办业务主键',
    proc_status  TINYINT     NOT NULL DEFAULT 1 COMMENT '处理状态：1-处理中 2-成功 3-失败',
    fail_code    VARCHAR(32) NOT NULL DEFAULT '' COMMENT '失败错误码',
    gmt_create   DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    gmt_modified DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_todo_request_log_key (tenant_id, user_id, biz_type, request_id),
    KEY idx_todo_request_log_item (item_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '创建请求幂等记录表';
