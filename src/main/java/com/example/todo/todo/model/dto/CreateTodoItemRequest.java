package com.example.todo.todo.model.dto;

/**
 * 新增待办事项入参。
 */
public class CreateTodoItemRequest {

    private String title;
    private String description;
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
