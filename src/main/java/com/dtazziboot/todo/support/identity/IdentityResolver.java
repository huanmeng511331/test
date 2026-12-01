package com.dtazziboot.todo.support.identity;

/**
 * 当前身份解析器：统一登录态校验通过后由网关注入身份头
 *
 * @author AiWork
 * @date 2026/12/01
 */
public interface IdentityResolver {

    /**
     * 解析当前登录用户
     *
     * @return 当前用户上下文，缺失登录态时抛 COMMON_001，userId 为空时抛 COMMON_002
     */
    UserContext current();
}
