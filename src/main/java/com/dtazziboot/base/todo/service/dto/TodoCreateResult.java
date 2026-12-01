package com.dtazziboot.base.todo.service.dto;

import lombok.Getter;
import lombok.RequiredArgsConstructor;

/**
 * 新增待办事项结果（S01 出参）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Getter
@RequiredArgsConstructor
public class TodoCreateResult {

    /**
     * 新建待办记录ID
     */
    private final Long id;
}
