package com.example.todo.todo.service.impl;

import java.util.UUID;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DuplicateKeyException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.util.StringUtils;

import com.example.todo.common.BizException;
import com.example.todo.common.Constants;
import com.example.todo.common.ErrorCode;
import com.example.todo.common.UserContext;
import com.example.todo.todo.dao.mapper.TodoItemMapper;
import com.example.todo.todo.model.dto.CreateTodoItemRequest;
import com.example.todo.todo.model.entity.TodoItemDO;
import com.example.todo.todo.service.IdempotentService;
import com.example.todo.todo.service.TodoItemService;

/**
 * 待办事项服务实现。
 */
@Service
public class TodoItemServiceImpl implements TodoItemService {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoItemServiceImpl.class);

    private final TodoItemMapper todoItemMapper;
    private final IdempotentService idempotentService;

    public TodoItemServiceImpl(TodoItemMapper todoItemMapper, IdempotentService idempotentService) {
        this.todoItemMapper = todoItemMapper;
        this.idempotentService = idempotentService;
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public TodoItemDO createTodoItem(UserContext context, CreateTodoItemRequest request) {
        if (context == null || context.tenantId() == null || context.ownerId() == null) {
            throw new BizException(ErrorCode.COMMON_001);
        }
        if (request == null) {
            throw new BizException(ErrorCode.COMMON_002);
        }
        String title = sanitize(request.getTitle()).trim();
        if (!StringUtils.hasText(title)) {
            throw new BizException(ErrorCode.TODO_001);
        }
        if (title.length() > Constants.TITLE_MAX_LENGTH) {
            throw new BizException(ErrorCode.TODO_002);
        }
        String description = sanitize(request.getDescription());
        if (description.length() > Constants.DESCRIPTION_MAX_LENGTH) {
            throw new BizException(ErrorCode.TODO_003);
        }
        String idemKey = resolveIdemKey(request.getIdemKey(), context);
        if (isProvidedIdemKey(request.getIdemKey())) {
            TodoItemDO existing = idempotentService.findExisting(context.tenantId(), context.ownerId(), idemKey);
            if (existing != null) {
                LOGGER.info("幂等命中, tenantId={}, ownerId={}, idemKey={}, id={}",
                        context.tenantId(), context.ownerId(), idemKey, existing.getId());
                return existing;
            }
        }
        TodoItemDO todoItem = buildTodoItem(context, title, description, idemKey);
        try {
            todoItemMapper.insert(todoItem);
        } catch (DuplicateKeyException ex) {
            TodoItemDO existing = idempotentService.findExisting(context.tenantId(), context.ownerId(), idemKey);
            if (existing != null) {
                LOGGER.info("幂等键并发冲突，返回已存在记录, id={}", existing.getId());
                return existing;
            }
            LOGGER.error("待办事项保存失败", ex);
            throw new BizException(ErrorCode.TODO_005);
        } catch (RuntimeException ex) {
            LOGGER.error("待办事项保存失败, tenantId={}, ownerId={}", context.tenantId(), context.ownerId(), ex);
            throw new BizException(ErrorCode.TODO_005);
        }
        return todoItem;
    }

    private TodoItemDO buildTodoItem(UserContext context, String title, String description, String idemKey) {
        TodoItemDO todoItem = new TodoItemDO();
        todoItem.setTenantId(context.tenantId());
        todoItem.setOwnerId(context.ownerId());
        todoItem.setTitle(title);
        todoItem.setDescription(description);
        todoItem.setStatus(Constants.STATUS_TODO);
        todoItem.setIdemKey(idemKey);
        todoItem.setIsDeleted(Constants.NOT_DELETED);
        todoItem.setGmtCreate(java.time.LocalDateTime.now());
        todoItem.setGmtModified(todoItem.getGmtCreate());
        return todoItem;
    }

    private String resolveIdemKey(String idemKey, UserContext context) {
        if (!isProvidedIdemKey(idemKey)) {
            return UUID.randomUUID().toString();
        }
        String trimmed = idemKey.trim();
        if (trimmed.length() > Constants.IDEM_KEY_MAX_LENGTH) {
            throw new BizException(ErrorCode.COMMON_002, "幂等键长度超限");
        }
        return trimmed;
    }

    private boolean isProvidedIdemKey(String idemKey) {
        return StringUtils.hasText(idemKey);
    }

    /**
     * 去除控制字符并做 HTML 转义（R05）。
     */
    private String sanitize(String value) {
        if (value == null) {
            return "";
        }
        String noControl = value.replaceAll("[\\p{Cntrl}&&[^\\r\\n\\t]]", "");
        return noControl.replace("&", "&amp;")
                .replace("<", "&lt;")
                .replace(">", "&gt;")
                .replace("\"", "&quot;")
                .replace("'", "&#39;");
    }
}
