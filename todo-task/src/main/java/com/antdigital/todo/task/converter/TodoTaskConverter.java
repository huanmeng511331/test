package com.antdigital.todo.task.converter;

import com.antdigital.todo.audit.enums.OperateBizTypeEnum;
import com.antdigital.todo.audit.enums.OperateResultEnum;
import com.antdigital.todo.audit.enums.OperateTypeEnum;
import com.antdigital.todo.audit.model.cmd.OperateLogCmd;
import com.antdigital.todo.common.constant.CommonConstants;
import com.antdigital.todo.common.context.OperatorContext;
import com.antdigital.todo.task.constant.TodoTaskConstants;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import com.antdigital.todo.task.model.entity.TodoTaskDO;
import com.antdigital.todo.task.model.enums.TodoTaskStatusEnum;
import com.antdigital.todo.task.model.vo.TodoTaskVO;
import org.springframework.stereotype.Component;

import java.time.Clock;
import java.time.LocalDateTime;
import java.time.ZoneId;
import java.time.format.DateTimeFormatter;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * 待办事项模型转换器。
 */
@Component
public class TodoTaskConverter {

    private static final ZoneId BIZ_ZONE = ZoneId.of(CommonConstants.TIME_ZONE_ASIA_SHANGHAI);

    private static final DateTimeFormatter DATE_TIME_FORMATTER =
            DateTimeFormatter.ofPattern(TodoTaskConstants.DATE_TIME_PATTERN).withZone(BIZ_ZONE);

    private static final int DETAIL_NAME_PREVIEW_LENGTH = 64;

    private final Clock clock;

    /**
     * 生产装配入口：时钟显式绑定东八区，出参时间不受部署机 JVM 默认时区影响
     * （A11 / G14.4）。
     */
    public TodoTaskConverter() {
        this(Clock.system(BIZ_ZONE));
    }

    /**
     * 可注入时钟的构造器，便于单测固定时间。
     *
     * @param clock 时钟
     */
    public TodoTaskConverter(Clock clock) {
        this.clock = clock;
    }

    /**
     * 由命令对象与操作人构造待办数据对象。
     *
     * @param cmd       已校验并规范化的创建命令
     * @param operator  操作人上下文
     * @param requestId 已解析的幂等标识
     * @return 待办数据对象
     */
    public TodoTaskDO toDO(TodoTaskCreateCmd cmd, OperatorContext operator, String requestId) {
        LocalDateTime now = LocalDateTime.now(clock);
        TodoTaskDO todoTaskDO = new TodoTaskDO();
        todoTaskDO.setTaskName(cmd.getTaskName());
        todoTaskDO.setTaskDesc(cmd.getTaskDesc() == null ? "" : cmd.getTaskDesc());
        todoTaskDO.setStatus(TodoTaskStatusEnum.PENDING.getCode());
        todoTaskDO.setCreatorId(operator.userId());
        todoTaskDO.setCreatorName(operator.userName());
        todoTaskDO.setTenantId(operator.tenantId());
        todoTaskDO.setRequestId(requestId);
        todoTaskDO.setDeleted(TodoTaskConstants.NOT_DELETED);
        todoTaskDO.setGmtCreate(now);
        todoTaskDO.setGmtModified(now);
        return todoTaskDO;
    }

    /**
     * 数据对象转展示对象。
     *
     * @param todoTaskDO 待办数据对象
     * @return 待办展示对象
     */
    public TodoTaskVO toVO(TodoTaskDO todoTaskDO) {
        TodoTaskVO todoTaskVO = new TodoTaskVO();
        todoTaskVO.setId(todoTaskDO.getId() == null ? null : String.valueOf(todoTaskDO.getId()));
        todoTaskVO.setTaskName(todoTaskDO.getTaskName());
        todoTaskVO.setTaskDesc(todoTaskDO.getTaskDesc());
        todoTaskVO.setStatus(todoTaskDO.getStatus());
        todoTaskVO.setCreatorId(todoTaskDO.getCreatorId());
        todoTaskVO.setCreatorName(todoTaskDO.getCreatorName());
        todoTaskVO.setTenantId(todoTaskDO.getTenantId());
        todoTaskVO.setGmtCreate(todoTaskDO.getGmtCreate() == null
                ? null : todoTaskDO.getGmtCreate().format(DATE_TIME_FORMATTER));
        return todoTaskVO;
    }

    /**
     * 构造创建动作的操作日志命令。
     *
     * @param todoTaskDO 已落库的待办数据对象
     * @param operator   操作人上下文
     * @param requestId  幂等标识
     * @return 操作日志命令
     */
    public OperateLogCmd toAuditCmd(TodoTaskDO todoTaskDO, OperatorContext operator, String requestId) {
        OperateLogCmd operateLogCmd = new OperateLogCmd();
        operateLogCmd.setBizType(OperateBizTypeEnum.TODO_TASK.getCode());
        operateLogCmd.setBizId(String.valueOf(todoTaskDO.getId()));
        operateLogCmd.setOperateType(OperateTypeEnum.CREATE.getCode());
        operateLogCmd.setOperatorId(operator.userId());
        operateLogCmd.setOperatorName(operator.userName());
        operateLogCmd.setTenantId(operator.tenantId());
        operateLogCmd.setRequestId(requestId);
        operateLogCmd.setOperateResult(OperateResultEnum.SUCCESS.getCode());
        operateLogCmd.setClientIp(operator.clientIp());
        operateLogCmd.setDetail(buildDetail(todoTaskDO));
        return operateLogCmd;
    }

    private Map<String, Object> buildDetail(TodoTaskDO todoTaskDO) {
        String taskName = todoTaskDO.getTaskName() == null ? "" : todoTaskDO.getTaskName();
        String preview = taskName.length() <= DETAIL_NAME_PREVIEW_LENGTH
                ? taskName : taskName.substring(0, DETAIL_NAME_PREVIEW_LENGTH);
        Map<String, Object> detail = new LinkedHashMap<>();
        detail.put("taskName", preview);
        detail.put("status", todoTaskDO.getStatus());
        detail.put("source", "oneapi");
        return detail;
    }
}
