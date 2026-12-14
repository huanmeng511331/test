package com.dtazziboot.todo.service.impl;

import com.dtazziboot.todo.api.request.CreateTodoItemRequest;
import com.dtazziboot.todo.common.constant.DeletedEnum;
import com.dtazziboot.todo.common.constant.ErrorCode;
import com.dtazziboot.todo.common.constant.TodoConst;
import com.dtazziboot.todo.common.constant.TodoStatusEnum;
import com.dtazziboot.todo.common.context.OperatorContext;
import com.dtazziboot.todo.common.exception.BusinessException;
import com.dtazziboot.todo.dao.entity.TodoItemDO;
import com.dtazziboot.todo.dao.entity.TodoRequestLogDO;
import com.dtazziboot.todo.dao.mapper.TodoItemMapper;
import com.dtazziboot.todo.model.vo.TodoItemVO;
import com.dtazziboot.todo.service.TodoItemService;
import com.dtazziboot.todo.service.TodoRequestLogService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataAccessException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.regex.Pattern;

/**
 * 待办事项领域服务实现
 *
 * <p>事务边界：todo_item 与 todo_request_log 的写入在同一本地事务内，任一步失败整体回滚。
 * 并发控制：先查后插 + 唯一索引 {@code uk_todo_request_log_req} 兜底，冲突后以只读方式回读历史结果。</p>
 *
 * @author AiWork
 * @date 2026/12/14
 */
@Service
public class TodoItemServiceImpl implements TodoItemService {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoItemServiceImpl.class);

    /**
     * 幂等键字符白名单（R04）
     */
    private static final Pattern REQUEST_ID_PATTERN = Pattern.compile("^[A-Za-z0-9_-]{1,64}$");

    private final TodoItemMapper todoItemMapper;

    private final TodoRequestLogService todoRequestLogService;

    /**
     * 构造待办领域服务
     *
     * @param todoItemMapper        待办数据访问接口
     * @param todoRequestLogService 幂等支撑服务
     */
    public TodoItemServiceImpl(TodoItemMapper todoItemMapper, TodoRequestLogService todoRequestLogService) {
        this.todoItemMapper = todoItemMapper;
        this.todoRequestLogService = todoRequestLogService;
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public TodoItemVO createTodoItem(CreateTodoItemRequest request, OperatorContext operator) {
        long startTime = System.currentTimeMillis();
        // 前置校验 R05：操作人上下文必须完整
        checkOperator(operator);
        String title = normalizeTitle(request == null ? null : request.getTitle());
        String description = normalizeDescription(request == null ? null : request.getDescription());
        String requestId = normalizeRequestId(request == null ? null : request.getRequestId());
        Long tenantId = operator.tenantId();
        Long ownerId = operator.userId();

        TodoItemDO existingItem = findExistingItem(tenantId, ownerId, requestId);
        if (existingItem != null) {
            LOGGER.info("命中幂等, todoId:{}, ownerId:{}", existingItem.getId(), ownerId);
            return convertToVO(existingItem, Boolean.TRUE);
        }

        TodoItemDO newItem = buildNewItem(tenantId, ownerId, title, description, requestId);
        try {
            todoItemMapper.insert(newItem);
            if (requestId != null && !todoRequestLogService.register(tenantId, ownerId, requestId, newItem.getId())) {
                // 并发同幂等键：本轮事务已写入一条重复待办，需回滚后回读首次结果
                throw new ConcurrentDuplicateException(newItem.getId());
            }
        } catch (ConcurrentDuplicateException e) {
            throw e;
        } catch (DataAccessException e) {
            LOGGER.error("创建待办失败, ownerId:{}, tenantId:{}, traceId:{}",
                    ownerId, tenantId, operator.traceId(), e);
            throw new BusinessException(ErrorCode.TODO_006, e);
        }

        LOGGER.info("创建待办成功, todoId:{}, ownerId:{}, traceId:{}, cost:{}ms",
                newItem.getId(), ownerId, operator.traceId(), System.currentTimeMillis() - startTime);
        return convertToVO(newItem, Boolean.FALSE);
    }

    @Override
    public TodoItemVO getTodoItemById(Long id, OperatorContext operator) {
        // R12：id 必须为正整数
        if (id == null || id <= 0) {
            throw new BusinessException(ErrorCode.TODO_007);
        }
        checkOperator(operator);
        // R10/R13：查询强制携带 tenant_id + owner_id + is_deleted=0
        TodoItemDO item = todoItemMapper.selectByIdAndOwner(id, operator.tenantId(), operator.userId());
        if (item == null) {
            // 不存在与越权统一提示，避免 ID 探测
            throw new BusinessException(ErrorCode.TODO_005);
        }
        return convertToVO(item, null);
    }

    /**
     * 校验操作人上下文（R05）
     *
     * @param operator 操作人上下文
     */
    private void checkOperator(OperatorContext operator) {
        if (operator == null || operator.userId() == null || operator.userId() <= 0) {
            throw new BusinessException(ErrorCode.AUTH_001);
        }
        if (operator.tenantId() == null || operator.tenantId() <= 0) {
            throw new BusinessException(ErrorCode.SYSTEM_001);
        }
    }

    /**
     * 幂等命中查询：无幂等键则直接跳过
     *
     * @param tenantId  租户 ID
     * @param ownerId   归属人用户 ID
     * @param requestId 幂等键，可为 null
     * @return 历史待办记录，未命中返回 null
     */
    private TodoItemDO findExistingItem(Long tenantId, Long ownerId, String requestId) {
        if (requestId == null) {
            return null;
        }
        TodoRequestLogDO requestLog = todoRequestLogService.queryByRequestId(tenantId, ownerId, requestId);
        if (requestLog == null || requestLog.getItemId() == null) {
            return null;
        }
        TodoItemDO item = todoItemMapper.selectByIdAndOwner(requestLog.getItemId(), tenantId, ownerId);
        if (item == null) {
            // 幂等记录与待办不一致：属数据异常，转人工修数
            LOGGER.error("幂等记录对应待办缺失, requestLogId:{}, itemId:{}, ownerId:{}",
                    requestLog.getId(), requestLog.getItemId(), ownerId);
            throw new BusinessException(ErrorCode.TODO_006);
        }
        return item;
    }

    /**
     * 校验并归一化事项名称（R01/R02）
     *
     * @param rawTitle 原始名称
     * @return 去首尾空格后的名称
     */
    private String normalizeTitle(String rawTitle) {
        String title = rawTitle == null ? "" : rawTitle.trim();
        if (title.isEmpty()) {
            throw new BusinessException(ErrorCode.TODO_001);
        }
        if (title.codePointCount(0, title.length()) > TodoConst.TITLE_MAX_LEN) {
            throw new BusinessException(ErrorCode.TODO_002);
        }
        return title;
    }

    /**
     * 校验并归一化事项描述（R03）
     *
     * @param rawDescription 原始描述，可为 null
     * @return 描述，null 归一化为空串
     */
    private String normalizeDescription(String rawDescription) {
        String description = rawDescription == null ? "" : rawDescription;
        if (description.codePointCount(0, description.length()) > TodoConst.DESC_MAX_LEN) {
            throw new BusinessException(ErrorCode.TODO_003);
        }
        return description;
    }

    /**
     * 校验并归一化幂等键（R04）
     *
     * @param rawRequestId 原始幂等键，可为 null
     * @return 归一化后的幂等键，为空返回 null（跳过幂等）
     */
    private String normalizeRequestId(String rawRequestId) {
        if (rawRequestId == null || rawRequestId.isBlank()) {
            return null;
        }
        String requestId = rawRequestId.trim();
        if (!REQUEST_ID_PATTERN.matcher(requestId).matches()) {
            throw new BusinessException(ErrorCode.TODO_004);
        }
        return requestId;
    }

    /**
     * 构建新待办记录（R07：服务端强制赋值 status/version/is_deleted）
     *
     * @param tenantId    租户 ID
     * @param ownerId     归属人用户 ID
     * @param title       事项名称
     * @param description 事项描述
     * @param requestId   幂等键，可为 null
     * @return 待写入的待办记录
     */
    private TodoItemDO buildNewItem(Long tenantId, Long ownerId, String title, String description, String requestId) {
        TodoItemDO item = new TodoItemDO();
        item.setTenantId(tenantId);
        item.setOwnerId(ownerId);
        item.setTitle(title);
        item.setDescription(description);
        item.setStatus(TodoStatusEnum.PENDING.getCode());
        item.setRequestId(requestId == null ? "" : requestId);
        item.setVersion(TodoConst.DEFAULT_VERSION);
        item.setIsDeleted(DeletedEnum.NOT_DELETED.getCode());
        return item;
    }

    /**
     * 数据对象转视图对象
     *
     * @param item       待办记录
     * @param duplicated 是否命中幂等，查询接口传 null
     * @return 视图对象
     */
    private TodoItemVO convertToVO(TodoItemDO item, Boolean duplicated) {
        TodoItemVO vo = new TodoItemVO();
        vo.setId(item.getId());
        vo.setTitle(item.getTitle());
        vo.setDescription(item.getDescription());
        vo.setStatus(item.getStatus());
        vo.setDuplicated(duplicated);
        vo.setGmtCreate(item.getGmtCreate());
        vo.setGmtModified(item.getGmtModified());
        return vo;
    }

    /**
     * 并发同幂等键的内部信号异常，用于触发事务回滚后回读首次结果
     */
    private static final class ConcurrentDuplicateException extends RuntimeException {

        private static final long serialVersionUID = 1L;

        private ConcurrentDuplicateException(Long itemId) {
            super("幂等键并发冲突, itemId:" + itemId);
        }
    }
}
