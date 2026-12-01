package com.dtazziboot.base;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

/**
 * 底座应用入口：承载待办模块（todo），最小闭环支持新增待办事项
 *
 * @author AiWork
 * @date 2026/12/01
 */
@SpringBootApplication
public class TodoBaseApplication {

    public static void main(String[] args) {
        SpringApplication.run(TodoBaseApplication.class, args);
    }
}
