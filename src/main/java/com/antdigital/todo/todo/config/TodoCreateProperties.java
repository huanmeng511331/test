package com.antdigital.todo.todo.config;

import com.antdigital.todo.common.constant.TodoConstants;
import jakarta.validation.constraints.Min;
import java.util.ArrayList;
import java.util.List;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;

/**
 * 创建待办事项相关配置（系分 R08 / R09 / 7.2 灰度）。
 *
 * @author AiWork
 */
@ConfigurationProperties(prefix = "todo.create")
@Validated
public class TodoCreateProperties {

    /** 创建功能总开关。 */
    private boolean enabled = true;

    /** 灰度租户尾号集合；为空表示全量放开。 */
    private List<String> grayTenants = new ArrayList<>();

    /** 单用户创建 QPS 上限，必须为正数，避免误配置静默关闭限流。 */
    @Min(value = 1, message = "todo.create.user-qps-limit 必须大于 0")
    private int userQpsLimit = TodoConstants.DEFAULT_USER_QPS_LIMIT;

    /** 集群创建 QPS 上限（单实例额度），必须为正数。 */
    @Min(value = 1, message = "todo.create.cluster-qps-limit 必须大于 0")
    private int clusterQpsLimit = TodoConstants.DEFAULT_CLUSTER_QPS_LIMIT;

    public boolean isEnabled() {
        return enabled;
    }

    public void setEnabled(boolean enabled) {
        this.enabled = enabled;
    }

    public List<String> getGrayTenants() {
        return grayTenants;
    }

    public void setGrayTenants(List<String> grayTenants) {
        this.grayTenants = grayTenants == null ? new ArrayList<>() : grayTenants;
    }

    public int getUserQpsLimit() {
        return userQpsLimit;
    }

    public void setUserQpsLimit(int userQpsLimit) {
        this.userQpsLimit = userQpsLimit;
    }

    public int getClusterQpsLimit() {
        return clusterQpsLimit;
    }

    public void setClusterQpsLimit(int clusterQpsLimit) {
        this.clusterQpsLimit = clusterQpsLimit;
    }
}
