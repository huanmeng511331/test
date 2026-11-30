package com.antdigital.todo.common.id;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;

import java.util.UUID;
import java.util.regex.Pattern;

/**
 * 请求幂等标识解析器。
 *
 * <p>客户端未传时生成 32 位 UUID（去连字符）；传入时必须匹配 {@link #REQUEST_ID_PATTERN}。</p>
 */
@Component
public class RequestIdResolver {

    /** 幂等标识最大长度。 */
    public static final int REQUEST_ID_MAX_LENGTH = 64;

    /** 幂等标识合法格式。 */
    public static final String REQUEST_ID_PATTERN = "^[A-Za-z0-9_-]{8,64}$";

    private static final Pattern PATTERN = Pattern.compile(REQUEST_ID_PATTERN);

    /**
     * 解析幂等标识。
     *
     * @param requestIdFromBody 请求体中的幂等标识，可为空
     * @return 合法或新生成的幂等标识
     * @throws BusinessException 格式非法时抛出 {@code TODO_001}
     */
    public String resolve(String requestIdFromBody) {
        if (!StringUtils.hasText(requestIdFromBody)) {
            return UUID.randomUUID().toString().replace("-", "");
        }
        String requestId = requestIdFromBody.trim();
        if (!PATTERN.matcher(requestId).matches()) {
            throw new BusinessException(ResultCodeEnum.TODO_001);
        }
        return requestId;
    }
}
