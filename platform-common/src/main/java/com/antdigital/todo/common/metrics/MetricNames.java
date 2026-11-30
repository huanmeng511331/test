package com.antdigital.todo.common.metrics;

/**
 * 埋点指标名与标签名常量，与系分 §6.5 指标表、§7.1 埋点表一一对应。
 */
public final class MetricNames {

    /** 新增待办调用量。 */
    public static final String TODO_TASK_CREATE_TOTAL = "todo.task.create.total";

    /** 新增待办处理结果，标签 {@code code} 为结果码。 */
    public static final String TODO_TASK_CREATE_RESULT = "todo.task.create.result";

    /** 新增待办处理耗时，标签 {@code code} 为结果码。 */
    public static final String TODO_TASK_CREATE_RT = "todo.task.create.rt";

    /** 幂等命中次数。 */
    public static final String TODO_TASK_CREATE_IDEMPOTENT_HIT = "todo.task.create.idempotent_hit";

    /** 触发限流次数。 */
    public static final String TODO_TASK_CREATE_RATE_LIMITED = "todo.task.create.rate_limited";

    /** 审计写入次数。 */
    public static final String AUDIT_WRITE_TOTAL = "audit.write.total";

    /** 审计写入失败次数。 */
    public static final String AUDIT_WRITE_FAIL = "audit.write.fail";

    /** 标签名：调用场景。 */
    public static final String TAG_SCENE = "scene";

    /** 标签名：租户 ID。 */
    public static final String TAG_TENANT_ID = "tenant_id";

    /** 标签名：脱敏后的用户 ID。 */
    public static final String TAG_USER_ID = "user_id";

    /** 标签名：结果码。 */
    public static final String TAG_CODE = "code";

    /** 标签名：业务类型。 */
    public static final String TAG_BIZ_TYPE = "biz_type";

    /** 场景取值：新增待办。 */
    public static final String SCENE_CREATE_TODO = "create_todo";

    private MetricNames() {
        throw new IllegalStateException("Utility class");
    }
}
