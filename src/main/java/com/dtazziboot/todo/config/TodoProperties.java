package com.dtazziboot.todo.config;

import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.stereotype.Component;

/**
 * 待办模块配置项（功能开关与防重窗口）。
 */
@Component
@ConfigurationProperties(prefix = "todo.create")
public class TodoProperties {

    /** 新增入口功能开关，异常时可关闭。 */
    private boolean enabled = true;

    /** 内容短窗防重窗口（秒）。 */
    private long dedupWindowSeconds = 5L;

    /** 网关签名密钥，用于校验透传身份请求头未被客户端伪造。 */
    private String gatewaySignatureSecret = "";

    public boolean isEnabled() {
        return enabled;
    }

    public void setEnabled(boolean enabled) {
        this.enabled = enabled;
    }

    public long getDedupWindowSeconds() {
        return dedupWindowSeconds;
    }

    public void setDedupWindowSeconds(long dedupWindowSeconds) {
        this.dedupWindowSeconds = dedupWindowSeconds;
    }

    public String getGatewaySignatureSecret() {
        return gatewaySignatureSecret;
    }

    public void setGatewaySignatureSecret(String gatewaySignatureSecret) {
        this.gatewaySignatureSecret = gatewaySignatureSecret;
    }
}
