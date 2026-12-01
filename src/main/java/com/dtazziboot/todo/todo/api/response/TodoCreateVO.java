package com.dtazziboot.todo.todo.api.response;

/**
 * 新增待办事项响应数据（W01 data 部分）
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoCreateVO {

    /**
     * 待办业务主键，超长整数以字符串返回避免前端精度丢失
     */
    private String itemId;

    /**
     * 保存后的事项名称
     */
    private String title;

    /**
     * 事项状态
     */
    private Integer status;

    /**
     * 创建时间 yyyy-MM-dd HH:mm:ss
     */
    private String gmtCreate;

    /**
     * 是否为重复请求命中的首次结果
     */
    private Boolean duplicated;

    public String getItemId() {
        return itemId;
    }

    public void setItemId(String itemId) {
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
        return "TodoCreateVO{itemId='" + itemId + "', status=" + status
                + ", gmtCreate='" + gmtCreate + "', duplicated=" + duplicated + '}';
    }
}
