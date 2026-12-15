package com.dtazziboot.todo.service.impl;

import com.dtazziboot.todo.auth.LoginUser;
import com.dtazziboot.todo.auth.LoginUserContext;
import com.dtazziboot.todo.common.ResultCode;
import com.dtazziboot.todo.config.TodoProperties;
import com.dtazziboot.todo.exception.BizException;
import com.dtazziboot.todo.mapper.TodoItemMapper;
import com.dtazziboot.todo.model.dto.TodoItemCreateRequest;
import com.dtazziboot.todo.model.dto.TodoItemCreateResponse;
import com.dtazziboot.todo.model.entity.TodoItemDO;
import com.dtazziboot.todo.model.enums.DeleteFlagEnum;
import com.dtazziboot.todo.model.enums.TodoStatusEnum;
import com.dtazziboot.todo.service.TodoItemService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;

/**
 * 待办事项服务实现。
 *
 * <p>覆盖系分业务规则 R01~R06：登录态与归属校验、参数边界校验、归属强制取上下文、
 * 5 秒窗口内相同内容防重、默认状态填充。</p>
 */
@Service
public class TodoItemServiceImpl implements TodoItemService {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoItemServiceImpl.class);

    /** 事项名称最大长度。 */
    private static final int NAME_MAX_LENGTH = 100;
    /** 事项描述最大长度。 */
    private static final int DESCRIPTION_MAX_LENGTH = 500;
    /** 请求标识最大长度。 */
    private static final int REQUEST_ID_MAX_LENGTH = 64;

    private final TodoItemMapper todoItemMapper;
    private final TodoProperties todoProperties;

    public TodoItemServiceImpl(TodoItemMapper todoItemMapper, TodoProperties todoProperties) {
        this.todoItemMapper = todoItemMapper;
        this.todoProperties = todoProperties;
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public TodoItemCreateResponse create(TodoItemCreateRequest request) {
        long startTime = System.currentTimeMillis();
        // R01 登录态校验
        LoginUser loginUser = LoginUserContext.get();
        if (loginUser == null || isBlank(loginUser.getTenantId()) || isBlank(loginUser.getCreatorId())) {
            throw new BizException(ResultCode.UNAUTHORIZED);
        }
        if (!todoProperties.isEnabled()) {
            throw new BizException(ResultCode.FEATURE_DISABLED);
        }
        if (request == null) {
            throw new BizException(ResultCode.PARAM_INVALID, "请求参数格式错误");
        }
        // R02 / R03 参数边界校验
        String name = trimToEmpty(request.getName());
        if (name.isEmpty() || name.length() > NAME_MAX_LENGTH) {
            throw new BizException(ResultCode.PARAM_INVALID, "事项名称不能为空或长度超限");
        }
        String description = request.getDescription() == null ? "" : request.getDescription();
        if (description.length() > DESCRIPTION_MAX_LENGTH) {
            throw new BizException(ResultCode.PARAM_INVALID, "事项描述长度超出限制");
        }
        String requestId = request.getRequestId();
        if (requestId != null && requestId.length() > REQUEST_ID_MAX_LENGTH) {
            throw new BizException(ResultCode.PARAM_INVALID, "请求标识长度超出限制");
        }
        // R04 归属强制取上下文身份
        String tenantId = loginUser.getTenantId();
        String creatorId = loginUser.getCreatorId();
        // R05 内容短窗防重
        long windowSeconds = todoProperties.getDedupWindowSeconds();
        if (windowSeconds > 0) {
            LocalDateTime sinceTime = LocalDateTime.now().minusSeconds(windowSeconds);
            TodoItemDO duplicate = todoItemMapper.selectRecentDuplicate(tenantId, creatorId, name, description, sinceTime);
            if (duplicate != null) {
                LOGGER.info("命中短窗防重, tenantId={}, creatorId={}, id={}, requestId={}",
                        tenantId, creatorId, duplicate.getId(), requestId);
                return new TodoItemCreateResponse(duplicate.getId(), duplicate.getName(), duplicate.getDescription());
            }
        }
        // R06 默认字段填充并落库
        TodoItemDO todoItem = new TodoItemDO();
        todoItem.setTenantId(tenantId);
        todoItem.setCreatorId(creatorId);
        todoItem.setName(name);
        todoItem.setDescription(description);
        todoItem.setStatus(TodoStatusEnum.PENDING.getCode());
        todoItem.setIsDeleted(DeleteFlagEnum.NOT_DELETED.getCode());
        todoItem.setVersion(0);
        int affectedRows = todoItemMapper.insert(todoItem);
        if (affectedRows <= 0 || todoItem.getId() == null) {
            LOGGER.error("待办事项写入失败, tenantId={}, creatorId={}", tenantId, creatorId);
            throw new BizException(ResultCode.SYSTEM_ERROR);
        }
        LOGGER.info("待办事项创建成功, id={}, tenantId={}, creatorId={}, costMs={}",
                todoItem.getId(), tenantId, creatorId, System.currentTimeMillis() - startTime);
        return new TodoItemCreateResponse(todoItem.getId(), name, description);
    }

    private boolean isBlank(String value) {
        return value == null || value.trim().isEmpty();
    }

    private String trimToEmpty(String value) {
        return value == null ? "" : value.trim();
    }
}
