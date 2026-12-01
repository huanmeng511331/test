package com.dtazziboot.base.todo.dao.entity;

import lombok.Data;

import java.time.LocalDateTime;

/**
 * 待办事项数据对象，对应表 todo_item（系分 5.1.1.1）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Data
public class TodoItemDO {

    /**
     * 系统自增主键
     */
    private Long id;

    /**
     * 租户ID，租户隔离，取自登录态
     */
    private Long tenantId;

    /**
     * 创建人ID（底座登录账号），取自登录态
     */
    private Long creatorId;

    /**
     * 事项名称，trim 后 1~64 字符
     */
    private String name;

    /**
     * 事项描述，选填，trim 后不超过 512 字符，空存 ''
     */
    private String description;

    /**
     * 创建时间（服务端维护）
     */
    private LocalDateTime gmtCreate;

    /**
     * 修改时间（服务端维护）
     */
    private LocalDateTime gmtModified;
}
