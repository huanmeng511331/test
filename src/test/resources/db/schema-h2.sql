DROP TABLE IF EXISTS todo_item;

CREATE TABLE todo_item
(
    id           BIGINT       NOT NULL AUTO_INCREMENT,
    tenant_id    VARCHAR(32)  NOT NULL DEFAULT '',
    request_id   VARCHAR(64)  NOT NULL DEFAULT '',
    item_name    VARCHAR(128) NOT NULL DEFAULT '',
    description  VARCHAR(1024) NOT NULL DEFAULT '',
    creator      VARCHAR(64)  NOT NULL DEFAULT '',
    is_deleted   TINYINT      NOT NULL DEFAULT 0,
    gmt_create   TIMESTAMP    NOT NULL,
    gmt_modified TIMESTAMP    NOT NULL,
    CONSTRAINT pk_todo_item_id PRIMARY KEY (id)
);

CREATE UNIQUE INDEX uk_todo_item_tenant_req ON todo_item (tenant_id, request_id, is_deleted);
CREATE INDEX idx_todo_item_tenant_creator ON todo_item (tenant_id, creator, gmt_create);
