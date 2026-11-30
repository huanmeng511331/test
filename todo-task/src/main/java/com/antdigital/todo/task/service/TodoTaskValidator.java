package com.antdigital.todo.task.service;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.task.constant.TodoTaskConstants;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import jakarta.validation.ConstraintViolation;
import jakarta.validation.Validator;
import org.springframework.stereotype.Component;
import org.springframework.util.StringUtils;

import java.util.Map;
import java.util.Optional;
import java.util.regex.Pattern;

/**
 * 新增待办入参校验器。
 *
 * <p>先执行命令对象上的约束注解（必填层），再做内容规范化（去首尾空白、
 * 剔除 HTML 标签与脚本片段、过滤控制字符），最后做长度校验，
 * 并把规范化结果写回命令对象，保证落库内容与校验口径一致。</p>
 */
@Component
public class TodoTaskValidator {

    /** 约束注解命中的字段对应的结果码。 */
    private static final Map<String, ResultCodeEnum> ANNOTATION_RESULT_CODES =
            Map.of("taskName", ResultCodeEnum.TODO_002);

    private static final Pattern SCRIPT_BLOCK = Pattern.compile("(?is)<script\\b[^>]*>.*?</script>");

    private static final Pattern STYLE_BLOCK = Pattern.compile("(?is)<style\\b[^>]*>.*?</style>");

    private static final Pattern HTML_TAG = Pattern.compile("(?s)<[^>]*>");

    private static final Pattern JAVASCRIPT_PROTOCOL = Pattern.compile("(?i)javascript:");

    private static final Pattern EVENT_ATTRIBUTE = Pattern.compile("(?i)\\bon[a-z]+\\s*=");

    private static final Pattern CONTROL_CHARS = Pattern.compile("[\\p{Cntrl}&&[^\\n\\t]]");

    private final Validator beanValidator;

    public TodoTaskValidator(Validator beanValidator) {
        this.beanValidator = beanValidator;
    }

    /**
     * 校验并规范化创建入参。
     *
     * @param cmd 创建命令对象，校验通过后字段为规范化结果
     * @throws BusinessException 名称为空 {@code TODO_002}、名称超长 {@code TODO_003}、
     *                           描述超长 {@code TODO_004}
     */
    public void validate(TodoTaskCreateCmd cmd) {
        validateAnnotations(cmd);
        cmd.setTaskName(normalizeName(cmd.getTaskName()));
        cmd.setTaskDesc(normalizeDesc(cmd.getTaskDesc()));
        if (!StringUtils.hasText(cmd.getTaskName())) {
            throw new BusinessException(ResultCodeEnum.TODO_002);
        }
        if (codePointLength(cmd.getTaskName()) > TodoTaskConstants.TASK_NAME_MAX_LENGTH) {
            throw new BusinessException(ResultCodeEnum.TODO_003);
        }
        if (codePointLength(cmd.getTaskDesc()) > TodoTaskConstants.TASK_DESC_MAX_LENGTH) {
            throw new BusinessException(ResultCodeEnum.TODO_004);
        }
    }

    /**
     * 执行命令对象上的约束注解，并把违规字段映射为业务错误码。
     *
     * @param cmd 创建命令对象
     * @throws BusinessException 必填字段缺失 {@code TODO_002}；未映射的约束按 {@code TODO_001} 处理
     */
    private void validateAnnotations(TodoTaskCreateCmd cmd) {
        Optional<ConstraintViolation<TodoTaskCreateCmd>> violation =
                beanValidator.validate(cmd).stream().findFirst();
        if (violation.isEmpty()) {
            return;
        }
        ResultCodeEnum resultCode = ANNOTATION_RESULT_CODES.get(
                violation.get().getPropertyPath().toString());
        throw new BusinessException(resultCode == null ? ResultCodeEnum.TODO_001 : resultCode);
    }

    private String normalizeName(String rawName) {
        if (rawName == null) {
            return "";
        }
        String text = stripMarkup(rawName)
                .replace('\n', ' ')
                .replace('\r', ' ')
                .replace('\t', ' ');
        return text.strip();
    }

    private String normalizeDesc(String rawDesc) {
        if (rawDesc == null) {
            return "";
        }
        return stripMarkup(rawDesc).strip();
    }

    private String stripMarkup(String rawText) {
        String text = SCRIPT_BLOCK.matcher(rawText).replaceAll("");
        text = STYLE_BLOCK.matcher(text).replaceAll("");
        text = HTML_TAG.matcher(text).replaceAll("");
        text = JAVASCRIPT_PROTOCOL.matcher(text).replaceAll("");
        text = EVENT_ATTRIBUTE.matcher(text).replaceAll("");
        return CONTROL_CHARS.matcher(text).replaceAll("");
    }

    private int codePointLength(String text) {
        return text.codePointCount(0, text.length());
    }
}
