package com.dtazziboot.base.todo.dao.mapper;

import com.dtazziboot.base.todo.dao.entity.TodoItemDO;
import org.apache.ibatis.annotations.Mapper;

/**
 * 待办事项 Mapper（本期仅 insert，查询能力随后续演进补充）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Mapper
public interface TodoItemMapper {

    /**
     * 插入待办事项记录，自增主键回填至 todoItem.id
     *
     * @param todoItem 待办事项记录
     * @return 受影响行数
     */
    int insert(TodoItemDO todoItem);
}
