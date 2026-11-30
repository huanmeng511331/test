package com.antdigital.todo.todo.model.vo;

/**
 * 待办事项创建结果视图对象（系分 5.1.2 W01 出参）。
 *
 * <p>主键以字符串形式返回，避免前端精度丢失；时间格式 {@code yyyy-MM-dd HH:mm:ss}。</p>
 *
 * @author AiWork
 */
public class TodoItemVO {

    private String itemId;

    private String itemName;

    private String description;

    private String creator;

    private String gmtCreate;

    public String getItemId() {
        return itemId;
    }

    public void setItemId(String itemId) {
        this.itemId = itemId;
    }

    public String getItemName() {
        return itemName;
    }

    public void setItemName(String itemName) {
        this.itemName = itemName;
    }

    public String getDescription() {
        return description;
    }

    public void setDescription(String description) {
        this.description = description;
    }

    public String getCreator() {
        return creator;
    }

    public void setCreator(String creator) {
        this.creator = creator;
    }

    public String getGmtCreate() {
        return gmtCreate;
    }

    public void setGmtCreate(String gmtCreate) {
        this.gmtCreate = gmtCreate;
    }

    @Override
    public String toString() {
        return "TodoItemVO{itemId='" + itemId + '\''
                + ", itemName='" + itemName + '\''
                + ", creator='" + creator + '\''
                + ", gmtCreate='" + gmtCreate + '\''
                + '}';
    }
}
