package com.dtazziboot.todo.todo.model.dto;

/**
 * 创建待办结果
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoCreateResult {

    /**
     * 待办业务主键
     */
    private Long itemId;

    /**
     * 保存后的事项名称（规范化后）
     */
    private String title;

    /**
     * 事项状态
     */
    private Integer status;

    /**
     * 创建时间，格式 yyyy-MM-dd HH:mm:ss
     */
    private String gmtCreate;

    /**
     * 是否为幂等回放的首次结果
     */
    private Boolean duplicated;

    public Long getItemId() {
        return itemId;
    }

    public void setItemId(Long itemId) {
        this.itemId = itemId;
    }

    public String getTitle() {
        return title;
    }

    public void setTitle(String title) {
        this.title = title;
    }

    public Integer getStatus() {
        return status;
    }

    public void setStatus(Integer status) {
        this.status = status;
    }

    public String getGmtCreate() {
        return gmtCreate;
    }

    public void setGmtCreate(String gmtCreate) {
        this.gmtCreate = gmtCreate;
    }

    public Boolean getDuplicated() {
        return duplicated;
    }

    public void setDuplicated(Boolean duplicated) {
        this.duplicated = duplicated;
    }

    @Override
    public String toString() {
        return "TodoCreateResult{itemId=" + itemId + ", status=" + status
                + ", gmtCreate='" + gmtCreate + "', duplicated=" + duplicated + '}';
    }
}
