package com.dtazziboot.base.todo.service.dto;

import lombok.Data;

/**
 * 新增待办事项入参（W01/S01 共用）；归属字段（tenantId/creatorId）禁止从前端传入，
 * 一律由服务端从登录态注入（系分 R03）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Data
public class TodoCreateRequest {

    /**
     * 事项名称：必填，首尾空白 trim 后长度 1~64
     */
    private String name;

    /**
     * 事项描述：选填，默认空串，trim 后不超过 512 字符
     */
    private String description;
}
