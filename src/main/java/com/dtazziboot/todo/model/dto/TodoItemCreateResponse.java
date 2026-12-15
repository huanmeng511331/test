package com.dtazziboot.todo.model.dto;

/**
 * 新增待办事项出参数据。
 */
public class TodoItemCreateResponse {

    private Long id;
    private String name;
    private String description;

    public TodoItemCreateResponse() {
    }

    public TodoItemCreateResponse(Long id, String name, String description) {
        this.id = id;
        this.name = name;
        this.description = description;
    }

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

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
}
