package com.dtazziboot.base.todo.service.impl;

import com.dtazziboot.base.common.exception.BizException;
import com.dtazziboot.base.common.web.LoginUser;
import com.dtazziboot.base.common.web.UserContextHolder;
import com.dtazziboot.base.todo.constant.TodoErrorCodeEnum;
import com.dtazziboot.base.todo.dao.entity.TodoItemDO;
import com.dtazziboot.base.todo.dao.mapper.TodoItemMapper;
import com.dtazziboot.base.todo.service.TodoService;
import com.dtazziboot.base.todo.service.dto.TodoCreateRequest;
import com.dtazziboot.base.todo.service.dto.TodoCreateResult;
import lombok.extern.slf4j.Slf4j;
import org.apache.commons.lang3.StringUtils;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.dao.DataAccessException;
import org.springframework.stereotype.Service;

import java.time.LocalDateTime;

/**
 * 待办服务实现：新增待办事项（F01）
 * 职责：应急开关检查 → 登录态归属注入 → trim 规整 → 持久化；
 * 存储异常快速失败透出 TODO_999，不做服务端自动重试（避免重复记录，系分 5.1.3.1）
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Slf4j
@Service
public class TodoServiceImpl implements TodoService {

    private final TodoItemMapper todoItemMapper;

    /**
     * 创建功能应急开关：默认开启，可经配置一键关闭（系分 7.2/7.3 可灰度、可应急）
     */
    private final boolean createEnabled;

    public TodoServiceImpl(TodoItemMapper todoItemMapper,
            @Value("${todo.create.enabled:true}") boolean createEnabled) {
        this.todoItemMapper = todoItemMapper;
        this.createEnabled = createEnabled;
    }

    @Override
    public TodoCreateResult createTodo(TodoCreateRequest request) {
        if (!createEnabled) {
            throw new BizException(TodoErrorCodeEnum.CREATE_DISABLED);
        }
        // R03/R04：归属仅从登录态注入，不信任前端传入
        LoginUser loginUser = UserContextHolder.getUser();
        if (loginUser == null) {
            throw new BizException(TodoErrorCodeEnum.LOGIN_REQUIRED);
        }

        // R05：仅去除首尾空白，内部空白保留；描述空存 ''
        TodoItemDO todoItem = new TodoItemDO();
        todoItem.setTenantId(loginUser.getTenantId());
        todoItem.setCreatorId(loginUser.getUserId());
        todoItem.setName(StringUtils.trimToEmpty(request.getName()));
        todoItem.setDescription(StringUtils.trimToEmpty(request.getDescription()));
        LocalDateTime now = LocalDateTime.now();
        todoItem.setGmtCreate(now);
        todoItem.setGmtModified(now);

        try {
            int rows = todoItemMapper.insert(todoItem);
            if (rows != 1) {
                log.error("todo item insert affected unexpected rows: {}, tenantId: {}, creatorId: {}, nameLen: {}",
                        rows, loginUser.getTenantId(), loginUser.getUserId(), todoItem.getName().length());
                throw new BizException(TodoErrorCodeEnum.SYSTEM_ERROR);
            }
        } catch (DataAccessException e) {
            // 日志脱敏（系分 6.4.3.2）：不落全量内容，仅记录记录维度与内容长度
            log.error("todo item insert failed, tenantId: {}, creatorId: {}, nameLen: {}, descLen: {}",
                    loginUser.getTenantId(), loginUser.getUserId(),
                    todoItem.getName().length(), todoItem.getDescription().length(), e);
            throw new BizException(TodoErrorCodeEnum.SYSTEM_ERROR);
        }

        log.info("todo item created, id: {}, tenantId: {}, creatorId: {}, nameLen: {}",
                todoItem.getId(), loginUser.getTenantId(), loginUser.getUserId(), todoItem.getName().length());
        return new TodoCreateResult(todoItem.getId());
    }
}
