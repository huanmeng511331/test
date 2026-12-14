package com.dtazziboot.todo.api.request;

import com.dtazziboot.todo.common.constant.TodoConst;
import jakarta.validation.constraints.Size;

/**
 * 新增待办事项请求（O01）
 *
 * <p>基础长度约束由注解在 Controller 层完成，trim 与业务错误码映射由 Service 层完成。</p>
 *
 * @author AiWork
 * @date 2026/12/14
 */
public class CreateTodoItemRequest {

    /**
     * 事项名称，必填，去首尾空格后 1~128 字符
     */
    @Size(max = TodoConst.TITLE_MAX_LEN, message = "事项名称不能超过128个字符")
    private String title;

    /**
     * 事项描述，选填，≤1024 字符
     */
    @Size(max = TodoConst.DESC_MAX_LEN, message = "事项描述不能超过1024个字符")
    private String description;

    /**
     * 幂等键，选填，≤64 字符，仅含字母/数字/-/_
     */
    @Size(max = TodoConst.REQUEST_ID_MAX_LEN, message = "requestId不能超过64个字符")
    private String requestId;

    public String getTitle() {
        return title;
    }

    public void setTitle(String title) {
        this.title = title;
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

    @Override
    public String toString() {
        // 描述与幂等键不完整输出，避免日志膨胀
        return "CreateTodoItemRequest{title='" + title + "', requestId=" + requestId + '}';
    }
}
