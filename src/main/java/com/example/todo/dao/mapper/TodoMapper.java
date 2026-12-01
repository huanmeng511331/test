package com.example.todo.dao.mapper;

import com.example.todo.model.do.TodoDO;
import org.apache.ibatis.annotations.Mapper;

/**
 * 待办事项数据访问层
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Mapper
public interface TodoMapper {

    /**
     * 插入一条待办事项
     *
     * @param todoDO 待办事项数据对象
     * @return 影响行数
     */
    int insert(TodoDO todoDO);
}
