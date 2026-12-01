package com.dtazziboot.todo.support.util;

/**
 * 文本净化工具：裁剪首尾空白、移除不可见控制字符、转义危险字符
 *
 * @author AiWork
 * @date 2026/12/01
 */
public final class TextSanitizer {

    private TextSanitizer() {
        throw new IllegalStateException("Utility class");
    }

    /**
     * 裁剪首尾空白并移除不可见控制字符
     *
     * @param raw 原始文本，允许为 null
     * @return 规范化文本，入参为 null 时返回 null
     */
    public static String normalize(String raw) {
        if (raw == null) {
            return null;
        }
        StringBuilder builder = new StringBuilder(raw.length());
        for (int i = 0; i < raw.length(); i++) {
            char current = raw.charAt(i);
            if (!Character.isISOControl(current) || current == '\n' || current == '\t') {
                builder.append(current);
            }
        }
        return builder.toString().trim();
    }

    /**
     * 转义 HTML 危险字符，防止 XSS
     *
     * @param raw 规范化后的文本，允许为 null
     * @return 转义后的文本，入参为 null 时返回空串
     */
    public static String escapeHtml(String raw) {
        if (raw == null || raw.isEmpty()) {
            return "";
        }
        StringBuilder builder = new StringBuilder(raw.length() + 16);
        for (int i = 0; i < raw.length(); i++) {
            char current = raw.charAt(i);
            switch (current) {
                case '&' -> builder.append("&amp;");
                case '<' -> builder.append("&lt;");
                case '>' -> builder.append("&gt;");
                case '"' -> builder.append("&quot;");
                case '\'' -> builder.append("&#39;");
                default -> builder.append(current);
            }
        }
        return builder.toString();
    }

    /**
     * 按 Unicode 码点统计字符长度，避免 emoji 等多字节字符被误判
     *
     * @param text 文本，允许为 null
     * @return 码点数量，入参为 null 时返回 0
     */
    public static int codePointLength(String text) {
        if (text == null) {
            return 0;
        }
        return text.codePointCount(0, text.length());
    }
}
