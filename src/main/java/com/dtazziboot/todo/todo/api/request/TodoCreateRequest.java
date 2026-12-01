package com.dtazziboot.todo.todo.api.request;

/**
 * 新增待办事项请求体（W01）
 *
 * @author AiWork
 * @date 2026/12/01
 */
public class TodoCreateRequest {

    /**
     * 事项名称，必填，去首尾空白后 1~100 字符
     */
    private String title;

    /**
     * 事项描述，选填，去首尾空白后 0~1000 字符
     */
    private String content;

    /**
     * 客户端幂等键，选填，长度 ≤64，允许字母/数字/下划线/短横线
     */
    private String requestId;

    /**
     * 优先级 1/2/3，选填，默认 2
     */
    private Integer priority;

    /**
     * 截止时间，选填，本期接收但不落库
     */
    private String dueTime;

    public String getTitle() {
        return title;
    }

    public void setTitle(String title) {
        this.title = title;
    }

    public String getContent() {
        return content;
    }

    public void setContent(String content) {
        this.content = content;
    }

    public String getRequestId() {
        return requestId;
    }

    public void setRequestId(String requestId) {
        this.requestId = requestId;
    }

    public Integer getPriority() {
        return priority;
    }

    public void setPriority(Integer priority) {
        this.priority = priority;
    }

    public String getDueTime() {
        return dueTime;
    }

    public void setDueTime(String dueTime) {
        this.dueTime = dueTime;
    }

    @Override
    public String toString() {
        return "TodoCreateRequest{titleLength=" + (title == null ? 0 : title.length())
                + ", contentLength=" + (content == null ? 0 : content.length())
                + ", requestId='" + requestId + "', priority=" + priority + '}';
    }
}
