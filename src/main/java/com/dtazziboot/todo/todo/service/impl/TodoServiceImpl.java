package com.dtazziboot.todo.todo.service.impl;

import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;
import java.util.UUID;
import java.util.regex.Pattern;

import com.dtazziboot.todo.support.common.ErrorCode;
import com.dtazziboot.todo.support.exception.BusinessException;
import com.dtazziboot.todo.support.identity.UserContext;
import com.dtazziboot.todo.support.util.DateTimeSupport;
import com.dtazziboot.todo.support.util.SnowflakeIdGenerator;
import com.dtazziboot.todo.support.util.TextSanitizer;
import com.dtazziboot.todo.todo.api.request.TodoCreateRequest;
import com.dtazziboot.todo.todo.common.TodoConstants;
import com.dtazziboot.todo.todo.common.TodoDeletedEnum;
import com.dtazziboot.todo.todo.common.TodoPriorityEnum;
import com.dtazziboot.todo.todo.common.TodoStatusEnum;
import com.dtazziboot.todo.todo.dao.entity.TodoItemDO;
import com.dtazziboot.todo.todo.dao.mapper.TodoItemMapper;
import com.dtazziboot.todo.todo.model.dto.TodoCreateResult;
import com.dtazziboot.todo.todo.service.IdempotentService;
import com.dtazziboot.todo.todo.service.TodoService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.core.env.Environment;
import org.springframework.dao.DuplicateKeyException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/**
 * 待办事项业务实现：入参校验 → 幂等占位 → 落库 → 幂等确认
 *
 * @author AiWork
 * @date 2026/12/01
 */
@Service
public class TodoServiceImpl implements TodoService {

    private static final Logger logger = LoggerFactory.getLogger(TodoServiceImpl.class);

    /**
     * 幂等键合法字符
     */
    private static final Pattern REQUEST_ID_PATTERN = Pattern.compile(TodoConstants.REQUEST_ID_PATTERN);

    /**
     * 时间格式化器（GMT+8）
     */
    private static final DateTimeFormatter DATE_TIME_FORMATTER =
            DateTimeFormatter.ofPattern(TodoConstants.DATE_TIME_PATTERN)
                    .withZone(DateTimeSupport.BUSINESS_ZONE);

    private final TodoItemMapper todoItemMapper;

    private final IdempotentService idempotentService;

    private final SnowflakeIdGenerator idGenerator;

    /**
     * 运行时配置源：创建入口开关每次请求实时读取，支持配置中心热更新
     */
    private final Environment environment;

    public TodoServiceImpl(TodoItemMapper todoItemMapper,
                           IdempotentService idempotentService,
                           SnowflakeIdGenerator idGenerator,
                           Environment environment) {
        this.todoItemMapper = todoItemMapper;
        this.idempotentService = idempotentService;
        this.idGenerator = idGenerator;
        this.environment = environment;
    }

    @Override
    @Transactional(rollbackFor = Exception.class)
    public TodoCreateResult create(TodoCreateRequest request, UserContext userContext) {
        if (!isCreateEnabled()) {
            throw new BusinessException(ErrorCode.TODO_FEATURE_DISABLED);
        }
        String title = validateAndNormalizeTitle(request);
        String content = validateAndNormalizeContent(request);
        int priority = resolvePriority(request);
        String requestId = resolveRequestId(request);

        Long existedItemId = idempotentService.acquire(userContext, TodoConstants.BIZ_TYPE_TODO_CREATE, requestId);
        if (existedItemId != null) {
            return replay(userContext, requestId, existedItemId);
        }

        TodoItemDO record = buildRecord(userContext, requestId, title, content, priority);
        try {
            todoItemMapper.insert(record);
        } catch (DuplicateKeyException e) {
            // 唯一索引兜底：并发同幂等键命中，回查首次结果返回
            TodoItemDO duplicated = todoItemMapper.selectByRequestId(
                    userContext.getTenantId(), userContext.getUserId(), requestId);
            if (duplicated == null) {
                // 占位方尚未落库完成，置失败以允许同幂等键重试，避免永久停留处理中
                releaseQuietly(userContext, requestId, ErrorCode.TODO_DUPLICATED_PROCESSING.getCode());
                throw new BusinessException(ErrorCode.TODO_DUPLICATED_PROCESSING, e);
            }
            return toResult(duplicated, true);
        } catch (RuntimeException e) {
            // 业务/存储失败：主事务回滚，同时将幂等记录置为失败，允许同 requestId 重试
            logger.error("todo item create failed, tenantId={}, userId={}, requestId={}, ex={}",
                    userContext.getTenantId(), userContext.getUserId(), requestId, e.getClass().getSimpleName(), e);
            releaseQuietly(userContext, requestId, resolveFailCode(e));
            throw e;
        }
        idempotentService.confirm(userContext, TodoConstants.BIZ_TYPE_TODO_CREATE, requestId, record.getItemId());
        logger.info("todo item created, tenantId={}, userId={}, itemId={}, requestId={}",
                userContext.getTenantId(), userContext.getUserId(), record.getItemId(), requestId);
        return toResult(record, false);
    }

    /**
     * 读取创建入口开关，每次请求实时生效
     *
     * @return true 表示创建功能可用
     */
    private boolean isCreateEnabled() {
        return Boolean.parseBoolean(
                environment.getProperty(TodoConstants.CREATE_ENABLED_KEY, Boolean.TRUE.toString()));
    }

    /**
     * 幂等释放：失败补偿本身异常时仅记录日志，不覆盖原始业务异常
     *
     * @param userContext 当前用户
     * @param requestId   幂等键
     * @param failCode    失败错误码
     */
    private void releaseQuietly(UserContext userContext, String requestId, String failCode) {
        try {
            idempotentService.release(userContext, TodoConstants.BIZ_TYPE_TODO_CREATE, requestId, failCode);
        } catch (RuntimeException releaseException) {
            logger.error("idempotent release failed, tenantId={}, userId={}, requestId={}, failCode={}",
                    userContext.getTenantId(), userContext.getUserId(), requestId, failCode, releaseException);
        }
    }

    /**
     * 依据异常类型映射幂等记录失败错误码
     *
     * @param e 业务异常
     * @return 失败错误码
     */
    private String resolveFailCode(RuntimeException e) {
        if (e instanceof BusinessException businessException) {
            return businessException.getCode();
        }
        return ErrorCode.TODO_STORAGE_ERROR.getCode();
    }

    /**
     * 幂等回放：返回首次创建结果
     *
     * @param userContext 当前用户
     * @param requestId   幂等键
     * @param itemId      首次创建的待办业务主键
     * @return 首次创建结果，duplicated=true
     */
    private TodoCreateResult replay(UserContext userContext, String requestId, long itemId) {
        TodoItemDO existed = todoItemMapper.selectByItemId(userContext.getTenantId(), userContext.getUserId(), itemId);
        if (existed == null) {
            existed = todoItemMapper.selectByRequestId(userContext.getTenantId(), userContext.getUserId(), requestId);
        }
        if (existed == null) {
            throw new BusinessException(ErrorCode.TODO_DUPLICATED_PROCESSING);
        }
        return toResult(existed, true);
    }

    /**
     * 校验并规范化事项名称：去空白、净化、长度限制、转义
     *
     * @param request 创建入参
     * @return 可直接落库的名称
     */
    private String validateAndNormalizeTitle(TodoCreateRequest request) {
        String title = TextSanitizer.normalize(request.getTitle());
        if (title == null || title.isEmpty()) {
            throw new BusinessException(ErrorCode.TODO_TITLE_REQUIRED);
        }
        if (TextSanitizer.codePointLength(title) > TodoConstants.TITLE_MAX_LEN) {
            throw new BusinessException(ErrorCode.TODO_TITLE_TOO_LONG);
        }
        return fitToColumn(TextSanitizer.escapeHtml(title), TodoConstants.TITLE_COLUMN_MAX_LEN,
                ErrorCode.TODO_TITLE_TOO_LONG);
    }

    /**
     * 校验并规范化事项描述：允许为空，非空时校验长度、转义
     *
     * @param request 创建入参
     * @return 可直接落库的描述，未填写时为空串
     */
    private String validateAndNormalizeContent(TodoCreateRequest request) {
        String content = TextSanitizer.normalize(request.getContent());
        if (content == null || content.isEmpty()) {
            return "";
        }
        if (TextSanitizer.codePointLength(content) > TodoConstants.CONTENT_MAX_LEN) {
            throw new BusinessException(ErrorCode.TODO_CONTENT_TOO_LONG);
        }
        return fitToColumn(TextSanitizer.escapeHtml(content), TodoConstants.CONTENT_COLUMN_MAX_LEN,
                ErrorCode.TODO_CONTENT_TOO_LONG);
    }

    /**
     * 校验落库值不突破列宽：业务上限按原文校验，列宽按转义后实际写入值校验
     *
     * @param escaped     转义后的文本
     * @param columnMax   列宽字符数
     * @param tooLongCode 超长错误码
     * @return 转义后的文本
     */
    private String fitToColumn(String escaped, int columnMax, ErrorCode tooLongCode) {
        if (TextSanitizer.codePointLength(escaped) > columnMax) {
            throw new BusinessException(tooLongCode);
        }
        return escaped;
    }

    /**
     * 解析优先级，缺省为「中」
     *
     * @param request 创建入参
     * @return 优先级编码
     */
    private int resolvePriority(TodoCreateRequest request) {
        Integer priority = request.getPriority();
        if (priority == null) {
            return TodoPriorityEnum.MEDIUM.getCode();
        }
        if (!TodoPriorityEnum.isValid(priority)) {
            throw new BusinessException(ErrorCode.TODO_PRIORITY_INVALID);
        }
        return priority;
    }

    /**
     * 解析幂等键：未传入时由服务端生成，传入时校验格式
     *
     * @param request 创建入参
     * @return 幂等键
     */
    private String resolveRequestId(TodoCreateRequest request) {
        String requestId = request.getRequestId();
        if (requestId == null || requestId.isEmpty()) {
            return UUID.randomUUID().toString();
        }
        String trimmed = requestId.trim();
        if (trimmed.length() > TodoConstants.REQUEST_ID_MAX_LEN
                || !REQUEST_ID_PATTERN.matcher(trimmed).matches()) {
            throw new BusinessException(ErrorCode.TODO_REQUEST_ID_INVALID);
        }
        return trimmed;
    }

    /**
     * 构造待办事项数据对象，状态/删除标识/时间由代码强制赋值
     *
     * @param userContext 当前用户
     * @param requestId   幂等键
     * @param title       规范化名称
     * @param content     规范化描述
     * @param priority    优先级
     * @return 待办事项数据对象
     */
    private TodoItemDO buildRecord(UserContext userContext, String requestId,
                                   String title, String content, int priority) {
        LocalDateTime now = DateTimeSupport.nowInBusinessZone();
        TodoItemDO record = new TodoItemDO();
        record.setItemId(idGenerator.nextId());
        record.setTenantId(userContext.getTenantId());
        record.setUserId(userContext.getUserId());
        record.setTitle(title);
        record.setContent(content);
        record.setStatus(TodoStatusEnum.PENDING.getCode());
        record.setPriority(priority);
        record.setDueTime(null);
        record.setRequestId(requestId);
        record.setDeleted(TodoDeletedEnum.NOT_DELETED.getCode());
        record.setGmtCreate(now);
        record.setGmtModified(now);
        return record;
    }

    /**
     * 转换为创建结果
     *
     * @param record     待办事项数据对象
     * @param duplicated 是否为幂等回放
     * @return 创建结果
     */
    private TodoCreateResult toResult(TodoItemDO record, boolean duplicated) {
        TodoCreateResult result = new TodoCreateResult();
        result.setItemId(record.getItemId());
        result.setTitle(record.getTitle());
        result.setStatus(record.getStatus());
        result.setGmtCreate(record.getGmtCreate() == null
                ? null : DATE_TIME_FORMATTER.format(record.getGmtCreate()));
        result.setDuplicated(duplicated);
        return result;
    }
}
