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
import org.springframework.dao.DuplicateKeyException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Isolation;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.time.ZoneId;

/**
 * 待办事项服务实现。
 *
 * <p>覆盖系分业务规则 R01~R06：登录态与归属校验、参数边界校验、归属强制取上下文、
 * 5 秒窗口内相同内容防重、默认状态填充。</p>
 */
@Service
public class TodoItemServiceImpl implements TodoItemService {

    private static final Logger logger = LoggerFactory.getLogger(TodoItemServiceImpl.class);

    /** 事项名称最大长度。 */
    private static final int NAME_MAX_LENGTH = 100;
    /** 事项描述最大长度。 */
    private static final int DESCRIPTION_MAX_LENGTH = 500;
    /** 请求标识最大长度。 */
    private static final int REQUEST_ID_MAX_LENGTH = 64;
    /** 与数据库连接口径一致的时区，避免应用与 DB 时间偏移导致防重窗口失准。 */
    private static final ZoneId DB_ZONE_ID = ZoneId.of("Asia/Shanghai");

    private final TodoItemMapper todoItemMapper;
    private final TodoProperties todoProperties;

    public TodoItemServiceImpl(TodoItemMapper todoItemMapper, TodoProperties todoProperties) {
        this.todoItemMapper = todoItemMapper;
        this.todoProperties = todoProperties;
    }

    @Override
    @Transactional(rollbackFor = Exception.class, isolation = Isolation.READ_COMMITTED)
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
        // R05 第一层：requestId 幂等键，命中直接返回首次创建结果
        if (!isBlank(requestId)) {
            TodoItemDO existing = todoItemMapper.selectByRequestId(tenantId, creatorId, requestId);
            if (existing != null) {
                logger.info("命中请求幂等键, tenantId={}, creatorId={}, id={}, requestId={}",
                        tenantId, creatorId, existing.getId(), requestId);
                return new TodoItemCreateResponse(existing.getId(), existing.getName(), existing.getDescription());
            }
        }
        // R05 内容短窗防重
        long windowSeconds = todoProperties.getDedupWindowSeconds();
        if (windowSeconds > 0) {
            LocalDateTime sinceTime = LocalDateTime.now(DB_ZONE_ID).minusSeconds(windowSeconds);
            TodoItemDO duplicate = todoItemMapper.selectRecentDuplicate(
                    tenantId, creatorId, name, description, sinceTime);
            if (duplicate != null) {
                logger.info("命中短窗防重, tenantId={}, creatorId={}, id={}, requestId={}",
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
        todoItem.setRequestId(isBlank(requestId) ? null : requestId);
        todoItem.setStatus(TodoStatusEnum.PENDING.getCode());
        todoItem.setIsDeleted(DeleteFlagEnum.NOT_DELETED.getCode());
        todoItem.setVersion(0);
        int affectedRows;
        try {
            affectedRows = todoItemMapper.insert(todoItem);
        } catch (DuplicateKeyException ex) { logger.warn("并发创建命中唯一键, requestId={}", requestId);
            // 并发重复提交：唯一键 (tenant_id, creator_id, request_id) 兜底，返回首次创建结果
            TodoItemDO existing = todoItemMapper.selectByRequestId(tenantId, creatorId, requestId);
            if (existing != null) {
                logger.info("并发幂等命中唯一键, tenantId={}, creatorId={}, id={}, requestId={}",
                        tenantId, creatorId, existing.getId(), requestId);
                return new TodoItemCreateResponse(existing.getId(), existing.getName(), existing.getDescription());
            }
            throw ex;
        }
        if (affectedRows <= 0 || todoItem.getId() == null) {
            logger.error("待办事项写入失败, tenantId={}, creatorId={}", tenantId, creatorId);
            throw new BizException(ResultCode.SYSTEM_ERROR);
        }
        logger.info("待办事项创建成功, id={}, tenantId={}, creatorId={}, costMs={}",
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
