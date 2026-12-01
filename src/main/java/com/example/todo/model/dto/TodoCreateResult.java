package com.example.todo.model.dto;

/**
 * 新增待办事项结果对象
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoCreateResult {

    /** 新记录主键 */
    private Long id;

    public TodoCreateResult() {
    }

    public TodoCreateResult(Long id) {
        this.id = id;
    }

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }
}
