-- 集成测试用建表脚本（H2 MySQL 兼容模式），字段与生产 DDL 保持一致
DROP TABLE IF EXISTS biz_todo_task;
DROP TABLE IF EXISTS biz_operate_log;

CREATE TABLE biz_todo_task
(
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    task_name    VARCHAR(128)  NOT NULL DEFAULT '',
    task_desc    VARCHAR(1024) NOT NULL DEFAULT '',
    status       TINYINT       NOT NULL DEFAULT 0,
    creator_id   VARCHAR(64)   NOT NULL DEFAULT '',
    creator_name VARCHAR(64)   NOT NULL DEFAULT '',
    tenant_id    VARCHAR(64)   NOT NULL DEFAULT '',
    request_id   VARCHAR(64)   NOT NULL DEFAULT '',
    is_deleted   TINYINT       NOT NULL DEFAULT 0,
    gmt_create   TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    gmt_modified TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_biz_todo_task_req UNIQUE (creator_id, request_id)
);

CREATE TABLE biz_operate_log
(
    id             BIGINT AUTO_INCREMENT PRIMARY KEY,
    biz_type       VARCHAR(32)   NOT NULL DEFAULT '',
    biz_id         VARCHAR(64)   NOT NULL DEFAULT '',
    operate_type   VARCHAR(32)   NOT NULL DEFAULT '',
    operator_id    VARCHAR(64)   NOT NULL DEFAULT '',
    operator_name  VARCHAR(64)   NOT NULL DEFAULT '',
    tenant_id      VARCHAR(64)   NOT NULL DEFAULT '',
    request_id     VARCHAR(64)   NOT NULL DEFAULT '',
    operate_result TINYINT       NOT NULL DEFAULT 1,
    detail         VARCHAR(2048) NOT NULL DEFAULT '',
    client_ip      VARCHAR(64)   NOT NULL DEFAULT '',
    is_deleted     TINYINT       NOT NULL DEFAULT 0,
    gmt_create     TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    gmt_modified   TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP
);
