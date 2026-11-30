package com.antdigital.todo.todo.service.impl;

import com.antdigital.todo.common.constant.TodoConstants;
import com.antdigital.todo.common.context.InvokerContext;
import com.antdigital.todo.common.context.TraceContextHolder;
import com.antdigital.todo.common.exception.BizException;
import com.antdigital.todo.common.exception.TodoErrorEnum;
import com.antdigital.todo.common.util.TextUtil;
import com.antdigital.todo.todo.config.TodoCreateProperties;
import com.antdigital.todo.todo.model.dto.CreateTodoItemCmd;
import com.antdigital.todo.todo.model.entity.TodoItemDO;
import com.antdigital.todo.todo.model.vo.TodoItemVO;
import com.antdigital.todo.todo.repository.TodoItemRepository;
import com.antdigital.todo.todo.service.TodoItemService;
import com.antdigital.todo.todo.support.TodoCreateMetrics;
import java.time.Clock;
import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;
import java.util.List;
import java.util.regex.Pattern;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DuplicateKeyException;
import org.springframework.stereotype.Service;

/**
 * 待办事项服务实现：F01 新增、F02 校验清洗、F03 幂等、F04 结果返回、F05 埋点。
 *
 * <p>幂等策略为「应用层先查 + 数据库唯一索引兜底 + 冲突回查」，单表单条写入，无跨表事务。</p>
 *
 * @author AiWork
 */
@Service
public class TodoItemServiceImpl implements TodoItemService {

    private static final Logger LOGGER = LoggerFactory.getLogger(TodoItemServiceImpl.class);

    /** 幂等键格式：32~64 位字母、数字或中划线。 */
    private static final Pattern REQUEST_ID_PATTERN = Pattern.compile("^[A-Za-z0-9-]{32,64}$");

    /** 出参时间格式。 */
    private static final DateTimeFormatter GMT_CREATE_FORMATTER = DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss");

    private final TodoItemRepository todoItemRepository;

    private final TodoCreateProperties todoCreateProperties;

    private final TodoCreateMetrics todoCreateMetrics;

    private final Clock clock;

    public TodoItemServiceImpl(TodoItemRepository todoItemRepository,
                               TodoCreateProperties todoCreateProperties,
                               TodoCreateMetrics todoCreateMetrics,
                               Clock clock) {
        this.todoItemRepository = todoItemRepository;
        this.todoCreateProperties = todoCreateProperties;
        this.todoCreateMetrics = todoCreateMetrics;
        this.clock = clock;
    }

    @Override
    public TodoItemVO createTodoItem(CreateTodoItemCmd cmd, InvokerContext invoker) {
        long startMillis = clock.millis();
        try {
            return doCreateTodoItem(cmd, invoker, startMillis);
        } catch (RuntimeException ex) {
            todoCreateMetrics.record(resolveResultCode(ex), clock.millis() - startMillis, false);
            throw ex;
        }
    }

    private TodoItemVO doCreateTodoItem(CreateTodoItemCmd cmd, InvokerContext invoker, long startMillis) {
        String itemName = TextUtil.cleanText(cmd.getItemName());
        String description = TextUtil.cleanText(cmd.getDescription());
        String requestId = TextUtil.cleanText(cmd.getRequestId());

        validateItemName(itemName);
        validateDescription(description);
        validateRequestId(requestId);
        checkFeatureEnabled(invoker.tenantId());

        TodoItemDO existing = todoItemRepository.queryByRequestId(invoker.tenantId(), requestId);
        if (existing != null) {
            return buildIdempotentResult(existing, itemName, description, startMillis);
        }

        TodoItemDO record = buildRecord(invoker, requestId, itemName, description);
        boolean idempotentHit = false;
        try {
            int affectedRows = todoItemRepository.insert(record);
            if (affectedRows <= 0) {
                throw new BizException(TodoErrorEnum.SYSTEM_ERROR);
            }
        } catch (DuplicateKeyException ex) {
            LOGGER.warn("duplicate request id on insert, tenantId={}, requestId={}",
                    invoker.tenantId(), requestId);
            record = resolveConcurrentConflict(invoker.tenantId(), requestId, itemName, description);
            idempotentHit = true;
        }

        long costMillis = clock.millis() - startMillis;
        todoCreateMetrics.record(TodoErrorEnum.OK.getCode(), costMillis, idempotentHit);
        LOGGER.info("create todo item success, traceId={}, tenantId={}, creator={}, itemId={}, "
                        + "itemNameLength={}, idempotentHit={}, cost={}ms",
                TraceContextHolder.getTraceId(), invoker.tenantId(), invoker.creator(), record.getId(),
                TextUtil.codePointLength(itemName), idempotentHit, costMillis);
        return toVO(record);
    }

    private TodoItemVO buildIdempotentResult(TodoItemDO existing, String itemName, String description,
                                             long startMillis) {
        ensureSameContent(existing, itemName, description);
        long costMillis = clock.millis() - startMillis;
        todoCreateMetrics.record(TodoErrorEnum.OK.getCode(), costMillis, true);
        LOGGER.info("create todo item idempotent hit, traceId={}, tenantId={}, creator={}, itemId={}, cost={}ms",
                TraceContextHolder.getTraceId(), existing.getTenantId(), existing.getCreator(),
                existing.getId(), costMillis);
        return toVO(existing);
    }

    private TodoItemDO resolveConcurrentConflict(String tenantId, String requestId, String itemName,
                                                 String description) {
        TodoItemDO duplicated = todoItemRepository.queryByRequestId(tenantId, requestId);
        if (duplicated == null) {
            throw new BizException(TodoErrorEnum.SYSTEM_ERROR, TodoConstants.MSG_CONCURRENT_CONFLICT);
        }
        ensureSameContent(duplicated, itemName, description);
        return duplicated;
    }

    private void ensureSameContent(TodoItemDO existing, String itemName, String description) {
        String existingDescription = existing.getDescription() == null ? "" : existing.getDescription();
        if (!itemName.equals(existing.getItemName()) || !description.equals(existingDescription)) {
            throw new BizException(TodoErrorEnum.IDEMPOTENT_CONFLICT, TodoConstants.MSG_IDEMPOTENT_CONFLICT);
        }
    }

    private void validateItemName(String itemName) {
        int length = TextUtil.codePointLength(itemName);
        if (length < TodoConstants.ITEM_NAME_MIN_LEN || length > TodoConstants.ITEM_NAME_MAX_LEN) {
            throw new BizException(TodoErrorEnum.PARAM_INVALID, TodoConstants.MSG_ITEM_NAME_INVALID);
        }
    }

    private void validateDescription(String description) {
        if (TextUtil.codePointLength(description) > TodoConstants.DESCRIPTION_MAX_LEN) {
            throw new BizException(TodoErrorEnum.PARAM_INVALID, TodoConstants.MSG_DESCRIPTION_INVALID);
        }
    }

    private void validateRequestId(String requestId) {
        boolean lengthValid = requestId.length() >= TodoConstants.REQUEST_ID_MIN_LEN
                && requestId.length() <= TodoConstants.REQUEST_ID_MAX_LEN;
        if (!lengthValid || !REQUEST_ID_PATTERN.matcher(requestId).matches()
                || isPlaceholderRequestId(requestId)) {
            throw new BizException(TodoErrorEnum.PARAM_INVALID, TodoConstants.MSG_REQUEST_ID_INVALID);
        }
    }

    private boolean isPlaceholderRequestId(String requestId) {
        return requestId.chars().distinct().count() == 1;
    }

    private void checkFeatureEnabled(String tenantId) {
        if (!todoCreateProperties.isEnabled()) {
            throw new BizException(TodoErrorEnum.FEATURE_CLOSED);
        }
        List<String> grayTenants = todoCreateProperties.getGrayTenants();
        if (grayTenants == null || grayTenants.isEmpty()) {
            return;
        }
        String tenantTail = tenantId.substring(tenantId.length() - 1);
        if (!grayTenants.contains(tenantTail)) {
            throw new BizException(TodoErrorEnum.FEATURE_CLOSED);
        }
    }

    private TodoItemDO buildRecord(InvokerContext invoker, String requestId, String itemName, String description) {
        LocalDateTime now = LocalDateTime.now(clock);
        TodoItemDO record = new TodoItemDO();
        record.setTenantId(invoker.tenantId());
        record.setRequestId(requestId);
        record.setItemName(itemName);
        record.setDescription(description);
        record.setCreator(invoker.creator());
        record.setDeleted(TodoConstants.IS_DELETED_NO);
        record.setGmtCreate(now);
        record.setGmtModified(now);
        return record;
    }

    private TodoItemVO toVO(TodoItemDO record) {
        TodoItemVO todoItemVO = new TodoItemVO();
        todoItemVO.setItemId(record.getId() == null ? null : String.valueOf(record.getId()));
        todoItemVO.setItemName(record.getItemName());
        todoItemVO.setDescription(record.getDescription());
        todoItemVO.setCreator(record.getCreator());
        todoItemVO.setGmtCreate(record.getGmtCreate() == null
                ? null
                : GMT_CREATE_FORMATTER.format(record.getGmtCreate()));
        return todoItemVO;
    }

    private String resolveResultCode(RuntimeException ex) {
        if (ex instanceof BizException bizException) {
            return bizException.getErrorCode();
        }
        return TodoErrorEnum.SYSTEM_ERROR.getCode();
    }
}
