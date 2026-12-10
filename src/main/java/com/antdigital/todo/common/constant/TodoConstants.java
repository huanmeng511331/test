package com.antdigital.todo.common.constant;

/**
 * 待办事项业务常量（系分 5.1.1.2）。
 *
 * @author AiWork
 */
public final class TodoConstants {

    /** 事项名称最小长度（去首尾空白后）。 */
    public static final int ITEM_NAME_MIN_LEN = 1;

    /** 事项名称最大长度。 */
    public static final int ITEM_NAME_MAX_LEN = 128;

    /** 事项描述最大长度。 */
    public static final int DESCRIPTION_MAX_LEN = 1024;

    /** 幂等键最小长度。 */
    public static final int REQUEST_ID_MIN_LEN = 32;

    /** 幂等键最大长度。 */
    public static final int REQUEST_ID_MAX_LEN = 64;

    /** 逻辑删除标记：未删除。 */
    public static final int IS_DELETED_NO = 0;

    /** 逻辑删除标记：已删除。 */
    public static final int IS_DELETED_YES = 1;

    /** 单用户创建 QPS 默认上限。 */
    public static final int DEFAULT_USER_QPS_LIMIT = 20;

    /** 集群创建 QPS 默认上限。 */
    public static final int DEFAULT_CLUSTER_QPS_LIMIT = 200;

    /** 事项名称非法提示语。 */
    public static final String MSG_ITEM_NAME_INVALID = "事项名称不能为空或超过 128 字符";

    /** 事项描述非法提示语。 */
    public static final String MSG_DESCRIPTION_INVALID = "事项描述不能超过 1024 字符";

    /** 幂等键非法提示语。 */
    public static final String MSG_REQUEST_ID_INVALID = "请求标识非法";

    /** 幂等键内容冲突提示语。 */
    public static final String MSG_IDEMPOTENT_CONFLICT = "同一请求标识已存在内容不一致的待办事项";

    /** 并发创建冲突且回查失败提示语。 */
    public static final String MSG_CONCURRENT_CONFLICT = "待办事项创建冲突，请稍后重试";

    private TodoConstants() {
        throw new IllegalStateException("Utility class");
    }
}
