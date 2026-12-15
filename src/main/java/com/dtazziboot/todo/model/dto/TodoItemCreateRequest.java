package com.dtazziboot.todo.model.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * 新增待办事项入参。
 */
public class TodoItemCreateRequest {

    /** 事项名称，去除首尾空白后长度 1~100。 */
    @NotBlank(message = "事项名称不能为空或长度超限")
    @Size(max = 100, message = "事项名称不能为空或长度超限")
    private String name;

    /** 事项描述，长度 0~500，缺省为空串。 */
    @Size(max = 500, message = "事项描述长度超出限制")
    private String description;

    /** 客户端幂等请求标识。 */
    @Size(max = 64, message = "请求标识长度超出限制")
    private String requestId;

    public String getName() {
        return name;
    }

    public void setName(String name) {
        this.name = name;
    }

    public String getDescription() {
        return description;
    }

    public void setDescription(String description) {
        this.description = description;
    }

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
    }
}
