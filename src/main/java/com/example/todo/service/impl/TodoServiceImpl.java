package com.example.todo.service.impl;

import com.example.todo.common.constant.TodoErrorCode;
import com.example.todo.common.context.LoginContext;
import com.example.todo.common.context.LoginContextHolder;
import com.example.todo.common.enums.TodoStatusEnum;
import com.example.todo.common.exception.BusinessException;
import com.example.todo.dao.mapper.TodoMapper;
import com.example.todo.model.do.TodoDO;
import com.example.todo.model.dto.TodoCreateRequest;
import com.example.todo.model.dto.TodoCreateResult;
import com.example.todo.service.TodoService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/**
 * 待办事项业务服务实现类
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Service
public class TodoServiceImpl implements TodoService {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoServiceImpl.class);

    /** 事项名称最大长度 */
    private static final int TITLE_MAX_LENGTH = 100;

    /** 事项描述最大长度 */
    private static final int DESCRIPTION_MAX_LENGTH = 1000;

    private final TodoMapper todoMapper;

    public TodoServiceImpl(TodoMapper todoMapper) {
        this.todoMapper = todoMapper;
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public TodoCreateResult createTodo(TodoCreateRequest request) {
        String title = normalizeTitle(request.getTitle());
        String description = normalizeDescription(request.getDescription());
        validate(title, description);

        LoginContext loginContext = LoginContextHolder.get();
        if (loginContext == null) {
            throw new BusinessException(TodoErrorCode.NOT_LOGIN);
        }

        TodoDO todoDO = buildTodo(title, description, loginContext);
        int affected = todoMapper.insert(todoDO);
        if (affected != 1) {
            LOGGER.error("待办事项写入失败, affected={}, title={}", affected, title);
            throw new BusinessException(TodoErrorCode.SYSTEM_ERROR);
        }

        LOGGER.info("待办事项创建成功, id={}", todoDO.getId());
        return new TodoCreateResult(todoDO.getId());
    }

    /**
     * 去除事项名称首尾空格
     *
     * @param title 原始事项名称
     * @return 归一化后的事项名称，可能为 null
     */
    private String normalizeTitle(String title) {
        if (title == null) {
            return null;
        }
        return title.trim();
    }

    /**
     * 去除事项描述首尾空格
     *
     * @param description 原始事项描述
     * @return 归一化后的事项描述，可能为 null
     */
    private String normalizeDescription(String description) {
        if (description == null) {
            return null;
        }
        return description.trim();
    }

    /**
     * 业务规则校验
     *
     * @param title       归一化后的事项名称
     * @param description 归一化后的事项描述
     */
    private void validate(String title, String description) {
        if (title == null || title.isEmpty()) {
            throw new BusinessException(TodoErrorCode.TITLE_EMPTY);
        }
        if (title.length() > TITLE_MAX_LENGTH) {
            throw new BusinessException(TodoErrorCode.TITLE_TOO_LONG);
        }
        if (description != null && description.length() > DESCRIPTION_MAX_LENGTH) {
            throw new BusinessException(TodoErrorCode.DESCRIPTION_TOO_LONG);
        }
    }

    /**
     * 构建待办事项数据对象
     *
     * @param title        归一化后的事项名称
     * @param description  归一化后的事项描述
     * @param loginContext 登录上下文
     * @return 待办事项数据对象
     */
    private TodoDO buildTodo(String title, String description, LoginContext loginContext) {
        TodoDO todoDO = new TodoDO();
        todoDO.setTenantId(loginContext.getTenantId());
        todoDO.setUserId(loginContext.getUserId());
        todoDO.setTitle(title);
        todoDO.setDescription(description);
        todoDO.setStatus(TodoStatusEnum.PENDING.getCode());
        return todoDO;
    }
}
