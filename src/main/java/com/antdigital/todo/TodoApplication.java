package com.antdigital.todo;

import org.mybatis.spring.annotation.MapperScan;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.boot.context.properties.ConfigurationPropertiesScan;

/**
 * 待办事项服务启动类。
 *
 * @author AiWork
 */
@SpringBootApplication
@ConfigurationPropertiesScan
@MapperScan("com.antdigital.todo.todo.dao.mapper")
public class TodoApplication {

    public static void main(String[] args) {
        SpringApplication.run(TodoApplication.class, args);
    }
}
