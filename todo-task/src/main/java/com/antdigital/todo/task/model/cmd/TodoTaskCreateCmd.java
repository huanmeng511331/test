package com.antdigital.todo.task.model.cmd;

import jakarta.validation.constraints.NotBlank;

/**
 * 新增待办命令对象（请求体）。
 *
 * <p>只接收业务字段：创建人、租户、状态等受控字段不接受外部传入。</p>
 *
 * <p>必填规则以约束注解声明，由 {@code TodoTaskValidator} 编程触发并映射为
 * {@code TODO_002}；长度规则按 Unicode 码点计算（注解无法表达该语义），保留在
 * Validator 中实现。</p>
 */
public class TodoTaskCreateCmd {

    /** 事项名称。 */
    @NotBlank(message = "请填写事项名称")
    private String taskName;

    /** 事项描述。 */
    private String taskDesc;

    /** 请求幂等标识，客户端可选传入。 */
    private String requestId;

    public String getTaskName() {
        return taskName;
    }

    public void setTaskName(String taskName) {
        this.taskName = taskName;
    }

    public String getTaskDesc() {
        return taskDesc;
    }

    public void setTaskDesc(String taskDesc) {
        this.taskDesc = taskDesc;
    }

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
    }

    @Override
    public String toString() {
        return "TodoTaskCreateCmd{taskName='" + taskName + "', requestId='" + requestId + "'}";
    }
}
