package com.dtazziboot.todo.model.vo;

import com.fasterxml.jackson.annotation.JsonInclude;

import java.time.LocalDateTime;

/**
 * 待办事项视图对象
 *
 * @author AiWork
 * @date 2026/12/14
 */
public class TodoItemVO {

    /**
     * 待办 ID
     */
    private Long id;

    /**
     * 事项名称
     */
    private String title;

    /**
     * 事项描述
     */
    private String description;

    /**
     * 状态：0-待办中
     */
    private Integer status;

    /**
     * 是否命中幂等（仅创建接口返回，查询接口为 null 不输出）
     */
    @JsonInclude(JsonInclude.Include.ALWAYS)
    private Boolean duplicated;

    /**
     * 创建时间
     */
    private LocalDateTime gmtCreate;

    /**
     * 最近修改时间
     */
    private LocalDateTime gmtModified;

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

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

    public Integer getStatus() {
        return status;
    }

    public void setStatus(Integer status) {
        this.status = status;
    }

    public Boolean getDuplicated() {
        return duplicated;
    }

    public void setDuplicated(Boolean duplicated) {
        this.duplicated = duplicated;
    }

    public LocalDateTime getGmtCreate() {
        return gmtCreate;
    }

    public void setGmtCreate(LocalDateTime gmtCreate) {
        this.gmtCreate = gmtCreate;
    }

    public LocalDateTime getGmtModified() {
        return gmtModified;
    }

    public void setGmtModified(LocalDateTime gmtModified) {
        this.gmtModified = gmtModified;
    }

    @Override
    public String toString() {
        return "TodoItemVO{id=" + id + ", title='" + title + "', status=" + status
                + ", duplicated=" + duplicated + ", gmtCreate=" + gmtCreate + '}';
    }
}
