package com.antdigital.todo.task.config;

import com.antdigital.todo.task.model.enums.GrayModeEnum;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.stereotype.Component;

import java.util.ArrayList;
import java.util.List;

/**
 * 创建待办功能开关与限流配置，对应配置项前缀 {@code todo.task.create}。
 *
 * <p>配置中心不可用时使用本地默认值：开关默认开启、灰度默认全量、
 * 限流 10 次 / 60 秒。</p>
 *
 * <p>多副本部署时 {@code rate-limit} 为单副本阈值，实际全局阈值为
 * 「配置值 × 副本数」，需按副本数均分后配置。</p>
 */
@Component
@ConfigurationProperties(prefix = "todo.task.create")
public class TodoTaskCreateProperties {

    /** 创建功能总开关。 */
    private boolean enabled = true;

    /** 灰度模式。 */
    private GrayModeEnum grayMode = GrayModeEnum.FULL;

    /** 灰度租户白名单，仅 {@link GrayModeEnum#WHITE_LIST} 时生效。 */
    private List<String> grayTenants = new ArrayList<>();

    /** 单用户窗口内最大创建次数。 */
    private int rateLimit = 10;

    /** 限流窗口长度（秒）。 */
    private int rateLimitWindowSeconds = 60;

    public boolean isEnabled() {
        return enabled;
    }

    public void setEnabled(boolean enabled) {
        this.enabled = enabled;
    }

    public GrayModeEnum getGrayMode() {
        return grayMode;
    }

    public void setGrayMode(GrayModeEnum grayMode) {
        this.grayMode = grayMode;
    }

    public List<String> getGrayTenants() {
        return grayTenants;
    }

    public void setGrayTenants(List<String> grayTenants) {
        this.grayTenants = grayTenants == null ? new ArrayList<>() : grayTenants;
    }

    public int getRateLimit() {
        return rateLimit;
    }

    public void setRateLimit(int rateLimit) {
        this.rateLimit = rateLimit;
    }

    public int getRateLimitWindowSeconds() {
        return rateLimitWindowSeconds;
    }

    public void setRateLimitWindowSeconds(int rateLimitWindowSeconds) {
        this.rateLimitWindowSeconds = rateLimitWindowSeconds;
    }
}
