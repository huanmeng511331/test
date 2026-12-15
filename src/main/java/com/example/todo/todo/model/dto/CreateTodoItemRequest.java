package com.example.todo.todo.model.dto;

/**
 * 新增待办事项入参。
 */
public class CreateTodoItemRequest {

    /** 事项名称（必填，1~100 字符）。 */
    private String title;
    /** 事项描述（选填，0~1000 字符）。 */
    private String description;
    /** 幂等键（选填，≤64 字符，为空由服务端生成）。 */
    private String idemKey;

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

    public String getIdemKey() {
        return idemKey;
    }

    public void setIdemKey(String idemKey) {
        this.idemKey = idemKey;
    }
}
