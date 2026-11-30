package com.antdigital.todo.todo.model.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;

/**
 * 新增待办事项入参（系分 5.1.2 W01）。
 *
 * <p>{@code tenantId}、{@code creator} 由登录态注入，不接受前端入参；
 * 长度规则在 Service 清洗后按 R01 / R02 校验。</p>
 *
 * @author AiWork
 */
public class CreateTodoItemCmd {

    /** 事项名称，必填。 */
    @NotBlank(message = "事项名称不能为空")
    private String itemName;

    /** 事项描述，选填，缺省为空串。 */
    private String description;

    /** 幂等键，必填，32~64 位字母、数字或中划线。 */
    @NotBlank(message = "请求标识不能为空")
    @Pattern(regexp = "^[A-Za-z0-9-]{32,64}$", message = "请求标识非法")
    private String requestId;

    public String getItemName() {
        return itemName;
    }

    public void setItemName(String itemName) {
        this.itemName = itemName;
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

    /**
     * 日志用字符串：不输出事项名称与描述原文。
     *
     * @return 关键字段摘要
     */
    @Override
    public String toString() {
        return "CreateTodoItemCmd{itemNameLength=" + (itemName == null ? 0 : itemName.length())
                + ", descriptionLength=" + (description == null ? 0 : description.length())
                + ", requestIdLength=" + (requestId == null ? 0 : requestId.length())
                + '}';
    }
}
