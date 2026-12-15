package com.example.todo.todo.service.impl;

import java.util.UUID;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.slf4j.MDC;
import org.springframework.dao.DuplicateKeyException;
import org.springframework.stereotype.Service;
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
 *
 * <p>单表 INSERT 为单语句事务，不在方法级别开启事务：避免唯一键冲突后同一事务快照
 * 读不到并发已提交记录导致幂等失效；幂等回查由 {@link IdempotentService} 在独立事务执行。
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
    public TodoItemDO createTodoItem(UserContext context, CreateTodoItemRequest request) {
        if (context == null || context.tenantId() == null || context.ownerId() == null) {
            throw new BizException(ErrorCode.COMMON_001);
        }
        if (request == null) {
            throw new BizException(ErrorCode.COMMON_002);
        }
        String rawTitle = request.getTitle() == null ? "" : request.getTitle().trim();
        if (!StringUtils.hasText(rawTitle)) {
            throw new BizException(ErrorCode.TODO_001);
        }
        if (rawTitle.length() > Constants.TITLE_MAX_LENGTH) {
            throw new BizException(ErrorCode.TODO_002);
        }
        String rawDescription = request.getDescription() == null ? "" : request.getDescription().trim();
        if (rawDescription.length() > Constants.DESCRIPTION_MAX_LENGTH) {
            throw new BizException(ErrorCode.TODO_003);
        }
        String title = escapeAndFit(rawTitle, Constants.TITLE_MAX_LENGTH);
        String description = escapeAndFit(rawDescription, Constants.DESCRIPTION_MAX_LENGTH);
        String idemKey = resolveIdemKey(request.getIdemKey(), context);
        if (isProvidedIdemKey(request.getIdemKey())) {
            TodoItemDO existing = idempotentService.findExisting(context.tenantId(), context.ownerId(), idemKey);
            if (existing != null) {
                LOGGER.info("幂等命中, traceId={}, tenantId={}, ownerId={}, idemKey={}, id={}",
                        traceId(), context.tenantId(), context.ownerId(), idemKey, existing.getId());
                return existing;
            }
        }
        TodoItemDO todoItem = buildTodoItem(context, title, description, idemKey);
        try {
            todoItemMapper.insert(todoItem);
        } catch (DuplicateKeyException ex) {
            TodoItemDO existing = idempotentService.findExisting(context.tenantId(), context.ownerId(), idemKey);
            if (existing != null) {
                LOGGER.info("幂等键并发冲突，返回已存在记录, traceId={}, id={}",
                        traceId(), existing.getId());
                return existing;
            }
            LOGGER.error("待办事项保存失败, traceId={}, tenantId={}, ownerId={}",
                    traceId(), context.tenantId(), context.ownerId(), ex);
            throw new BizException(ErrorCode.TODO_005);
        } catch (RuntimeException ex) {
            LOGGER.error("待办事项保存失败, traceId={}, tenantId={}, ownerId={}",
                    traceId(), context.tenantId(), context.ownerId(), ex);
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
        todoItem.setGmtCreate(java.time.LocalDateTime.now(Constants.ZONE_ASIA_SHANGHAI));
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

    private String traceId() {
        return MDC.get(Constants.MDC_TRACE_ID);
    }

    /**
     * 在原始字符长度校验通过后做去控制字符与 HTML 转义（R05）；
     * 转义膨胀后按列宽安全截断，避免超长落库。
     */
    private String escapeAndFit(String raw, int maxLength) {
        String escaped = sanitize(raw);
        if (escaped.length() <= maxLength) {
            return escaped;
        }
        String cut = escaped.substring(0, maxLength);
        int entityStart = cut.lastIndexOf('&');
        if (entityStart >= 0 && cut.indexOf(';', entityStart) < 0) {
            cut = cut.substring(0, entityStart);
        }
        return cut;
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
