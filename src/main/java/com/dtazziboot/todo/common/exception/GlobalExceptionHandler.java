package com.dtazziboot.todo.common.exception;

import com.dtazziboot.todo.common.constant.ErrorCode;
import com.dtazziboot.todo.common.constant.TodoConst;
import com.dtazziboot.todo.common.context.OperatorContext;
import com.dtazziboot.todo.common.context.OperatorContextHolder;
import com.dtazziboot.todo.common.model.ApiResponse;
import jakarta.servlet.http.HttpServletRequest;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataAccessException;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.validation.BindException;
import org.springframework.validation.FieldError;
import org.springframework.web.HttpRequestMethodNotSupportedException;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.MissingServletRequestParameterException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.method.annotation.MethodArgumentTypeMismatchException;

/**
 * 全局异常处理器：业务异常返回对应错误码，其余统一转换为 {@code {code,msg,data}}
 *
 * @author AiWork
 * @date 2026/12/14
 */
@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    /**
     * 业务异常
     *
     * @param e 业务异常
     * @return 统一响应
     */
    @ExceptionHandler(BusinessException.class)
    public ResponseEntity<ApiResponse<Void>> handleBusinessException(BusinessException e) {
        ErrorCode errorCode = e.getErrorCode();
        // 校验失败属于用户输入问题，WARN 级别即可；系统类错误记 ERROR 并带堆栈
        if (errorCode.getHttpStatus() >= ErrorCode.SYSTEM_001.getHttpStatus()) {
            LOGGER.error("业务异常, code:{}, traceId:{}", errorCode.getCode(), currentTraceId(), e);
        } else {
            LOGGER.warn("业务异常, code:{}, msg:{}", errorCode.getCode(), errorCode.getMsg());
        }
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 请求体解析失败 / 字段校验失败 / 参数类型不匹配
     *
     * <p>字段校验失败按字段映射设计错误码（TODO_002~TODO_004），
     * 其余入参问题统一 TODO_007。</p>
     *
     * @param e 框架异常
     * @return 统一响应
     */
    @ExceptionHandler({MethodArgumentNotValidException.class, BindException.class,
            HttpMessageNotReadableException.class, MethodArgumentTypeMismatchException.class,
            MissingServletRequestParameterException.class})
    public ResponseEntity<ApiResponse<Void>> handleInvalidParam(Exception e) {
        LOGGER.warn("入参非法: {}, traceId:{}", describe(e), currentTraceId());
        ErrorCode errorCode = resolveParamErrorCode(e);
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 请求方法不支持
     *
     * @param e 框架异常
     * @return 统一响应
     */
    @ExceptionHandler(HttpRequestMethodNotSupportedException.class)
    public ResponseEntity<ApiResponse<Void>> handleMethodNotSupported(HttpRequestMethodNotSupportedException e) {
        LOGGER.warn("请求方法不支持: {}, traceId:{}", e.getMessage(), currentTraceId());
        ErrorCode errorCode = ErrorCode.TODO_007;
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 数据库访问异常
     *
     * <p>按接口语义区分：创建接口（写）→ TODO_006「创建待办失败」，
     * 查询接口（读）→ SYSTEM_002「依赖数据库不可用」，
     * 与系分 O01 / O02 错误码表保持一致。</p>
     *
     * @param e 数据访问异常
     * @param request 当前请求，用于判定接口语义
     * @return 统一响应
     */
    @ExceptionHandler(DataAccessException.class)
    public ResponseEntity<ApiResponse<Void>> handleDataAccessException(DataAccessException e,
                                                                       HttpServletRequest request) {
        ErrorCode errorCode = resolveDataAccessErrorCode(request);
        String uri = request == null ? null : request.getRequestURI();
        LOGGER.error("数据库访问异常, code:{}, uri:{}, traceId:{}",
                errorCode.getCode(), uri, currentTraceId(), e);
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 兜底异常，不向调用方暴露堆栈
     *
     * @param e 未预期异常
     * @return 统一响应
     */
    @ExceptionHandler(Exception.class)
    public ResponseEntity<ApiResponse<Void>> handleException(Exception e) {
        LOGGER.error("系统内部异常, traceId:{}", currentTraceId(), e);
        ErrorCode errorCode = ErrorCode.SYSTEM_001;
        return ResponseEntity.status(errorCode.getHttpStatus()).body(ApiResponse.fail(errorCode));
    }

    /**
     * 根据校验失败字段映射错误码
     *
     * @param e 框架异常
     * @return 错误码，无法定位字段时返回 TODO_007
     */
    private ErrorCode resolveParamErrorCode(Exception e) {
        FieldError fieldError = resolveFieldError(e);
        if (fieldError == null) {
            return ErrorCode.TODO_007;
        }
        return switch (fieldError.getField()) {
            case "title" -> fieldError.isBindingFailure() ? ErrorCode.TODO_007 : ErrorCode.TODO_002;
            case "description" -> ErrorCode.TODO_003;
            case "requestId" -> ErrorCode.TODO_004;
            default -> ErrorCode.TODO_007;
        };
    }

    /**
     * 按接口语义选择数据库异常错误码
     *
     * @param request 当前请求
     * @return 创建接口返回 TODO_006，其余返回 SYSTEM_002
     */
    private ErrorCode resolveDataAccessErrorCode(HttpServletRequest request) {
        if (request == null || request.getRequestURI() == null) {
            return ErrorCode.SYSTEM_002;
        }
        return request.getRequestURI().endsWith(TodoConst.CREATE_PATH_SUFFIX)
                ? ErrorCode.TODO_006 : ErrorCode.SYSTEM_002;
    }

    /**
     * 获取当前链路 ID：优先取操作人上下文，缺失时返回占位符
     *
     * @return 链路 ID
     */
    private String currentTraceId() {
        OperatorContext context = OperatorContextHolder.get();
        if (context == null || context.traceId() == null) {
            return TodoConst.UNKNOWN_TRACE_ID;
        }
        return context.traceId();
    }

    /**
     * 提取字段校验错误
     *
     * @param e 框架异常
     * @return 字段错误，非字段校验异常返回 null
     */
    private FieldError resolveFieldError(Exception e) {
        if (e instanceof MethodArgumentNotValidException validException) {
            return validException.getBindingResult().getFieldError();
        }
        if (e instanceof BindException bindException) {
            return bindException.getBindingResult().getFieldError();
        }
        return null;
    }

    /**
     * 提取入参非法原因，避免日志输出无信息量
     *
     * @param e 框架异常
     * @return 描述文本
     */
    private String describe(Exception e) {
        FieldError fieldError = resolveFieldError(e);
        if (fieldError == null) {
            return e.getMessage();
        }
        return fieldError.getField() + ":" + fieldError.getDefaultMessage();
    }
}
