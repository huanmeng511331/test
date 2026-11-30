package com.antdigital.todo.task.service;

import com.antdigital.todo.common.api.ResultCodeEnum;
import com.antdigital.todo.common.exception.BusinessException;
import com.antdigital.todo.task.model.cmd.TodoTaskCreateCmd;
import jakarta.validation.Validation;
import jakarta.validation.Validator;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.NullAndEmptySource;
import org.junit.jupiter.params.provider.ValueSource;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatCode;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

/**
 * 创建待办入参校验测试。
 */
class TodoTaskValidatorTest {

    private static final int NAME_MAX_LENGTH = 128;
    private static final int DESC_MAX_LENGTH = 1024;

    private static final Validator BEAN_VALIDATOR = Validation.buildDefaultValidatorFactory().getValidator();

    private final TodoTaskValidator todoTaskValidator = new TodoTaskValidator(BEAN_VALIDATOR);

    @ParameterizedTest
    @NullAndEmptySource
    @ValueSource(strings = {"   ", "\u3000\u3000", "\n\t"})
    @DisplayName("事项名称为空或纯空白时抛出 TODO_002")
    void should_throwTodo002_when_taskNameBlank(String taskName) {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd(taskName, "描述");

        // Act & Assert
        assertThatThrownBy(() -> todoTaskValidator.validate(cmd))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_002);
    }

    @Test
    @DisplayName("事项名称 128 字符时校验通过并去除首尾空白")
    void should_pass_when_taskNameExactlyMaxLength() {
        // Arrange
        String taskName = "务".repeat(NAME_MAX_LENGTH);
        TodoTaskCreateCmd cmd = buildCmd("  " + taskName + "  ", null);

        // Act
        assertThatCode(() -> todoTaskValidator.validate(cmd)).doesNotThrowAnyException();

        // Assert
        assertThat(cmd.getTaskName()).isEqualTo(taskName);
    }

    @Test
    @DisplayName("事项名称 129 字符时抛出 TODO_003")
    void should_throwTodo003_when_taskNameTooLong() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd("务".repeat(NAME_MAX_LENGTH + 1), null);

        // Act & Assert
        assertThatThrownBy(() -> todoTaskValidator.validate(cmd))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_003);
    }

    @Test
    @DisplayName("事项描述为空时按空串规范化")
    void should_normalizeToEmpty_when_taskDescNull() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd("整理季度预算初稿", null);

        // Act
        todoTaskValidator.validate(cmd);

        // Assert
        assertThat(cmd.getTaskDesc()).isEmpty();
    }

    @Test
    @DisplayName("事项描述 1024 字符时校验通过，1025 字符时抛出 TODO_004")
    void should_validateDescLength_when_descAtBoundary() {
        // Arrange
        TodoTaskCreateCmd maxCmd = buildCmd("整理季度预算初稿", "描".repeat(DESC_MAX_LENGTH));
        TodoTaskCreateCmd tooLongCmd = buildCmd("整理季度预算初稿", "描".repeat(DESC_MAX_LENGTH + 1));

        // Act & Assert
        assertThatCode(() -> todoTaskValidator.validate(maxCmd)).doesNotThrowAnyException();
        assertThatThrownBy(() -> todoTaskValidator.validate(tooLongCmd))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_004);
    }

    @Test
    @DisplayName("事项名称剔除 HTML 标签与脚本片段")
    void should_removeHtmlAndScript_when_taskNameContainsMarkup() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd("<b>整理预算</b><script>alert(1)</script>", "带 <i>标签</i> 的描述");

        // Act
        todoTaskValidator.validate(cmd);

        // Assert
        assertThat(cmd.getTaskName()).isEqualTo("整理预算");
        assertThat(cmd.getTaskDesc()).isEqualTo("带 标签 的描述");
    }

    @Test
    @DisplayName("事项名称为纯脚本片段时按空值处理")
    void should_throwTodo002_when_taskNameBecomesEmptyAfterSanitize() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd("<script>alert(1)</script>", null);

        // Act & Assert
        assertThatThrownBy(() -> todoTaskValidator.validate(cmd))
                .isInstanceOf(BusinessException.class)
                .extracting(exception -> ((BusinessException) exception).getResultCode())
                .isEqualTo(ResultCodeEnum.TODO_002);
    }

    @Test
    @DisplayName("事项名称内换行替换为空格，描述保留换行")
    void should_replaceNewlineInNameAndKeepNewlineInDesc_when_inputHasLineBreak() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd("整理\n季度预算", "第一行\n第二行");

        // Act
        todoTaskValidator.validate(cmd);

        // Assert
        assertThat(cmd.getTaskName()).isEqualTo("整理 季度预算");
        assertThat(cmd.getTaskDesc()).isEqualTo("第一行\n第二行");
    }

    @Test
    @DisplayName("事项名称剔除 javascript: 协议串")
    void should_removeJavascriptProtocol_when_taskNameContainsIt() {
        // Arrange
        TodoTaskCreateCmd cmd = buildCmd("javascript:alert(1)", null);

        // Act
        todoTaskValidator.validate(cmd);

        // Assert
        assertThat(cmd.getTaskName()).isEqualTo("alert(1)");
    }

    private TodoTaskCreateCmd buildCmd(String taskName, String taskDesc) {
        TodoTaskCreateCmd cmd = new TodoTaskCreateCmd();
        cmd.setTaskName(taskName);
        cmd.setTaskDesc(taskDesc);
        cmd.setRequestId("9f2c1b7a4e6d4d0f9a3c5e7b1d2f4a68");
        return cmd;
    }
}
