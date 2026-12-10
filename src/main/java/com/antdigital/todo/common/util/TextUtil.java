package com.antdigital.todo.common.util;

/**
 * 文本清洗工具：去首尾空白、过滤控制字符与零宽字符（系分 R03 / R07）。
 *
 * @author AiWork
 */
public final class TextUtil {

    /** ASCII 控制字符上界（0x00 ~ 0x1F）。 */
    private static final char CONTROL_CHAR_UPPER_BOUND = 0x1F;

    /** ASCII 删除控制字符（0x7F）。 */
    private static final char DELETE_CHAR = 0x7F;

    /** 零宽空格。 */
    private static final char ZERO_WIDTH_SPACE = '\u200B';

    /** 零宽非连接符。 */
    private static final char ZERO_WIDTH_NON_JOINER = '\u200D';

    /** 零宽不换行空格（BOM）。 */
    private static final char ZERO_WIDTH_NO_BREAK_SPACE = '\uFEFF';

    private TextUtil() {
        throw new IllegalStateException("Utility class");
    }

    /**
     * 清洗文本：过滤 ASCII 控制字符与零宽字符，再去首尾空白（含全角空格）。
     *
     * @param text 原始文本，可为 null
     * @return 清洗结果；入参为 null 时返回空串
     */
    public static String cleanText(String text) {
        if (text == null) {
            return "";
        }
        StringBuilder builder = new StringBuilder(text.length());
        for (int index = 0; index < text.length(); index++) {
            char current = text.charAt(index);
            if (isRemovable(current)) {
                continue;
            }
            builder.append(current);
        }
        return builder.toString().strip();
    }

    /**
     * 统计文本的字符数（按码点计算，与 MySQL varchar 字符长度语义一致）。
     *
     * @param text 文本，不允许为 null
     * @return 码点数量
     */
    public static int codePointLength(String text) {
        return text.codePointCount(0, text.length());
    }

    private static boolean isRemovable(char value) {
        return value <= CONTROL_CHAR_UPPER_BOUND
                || value == DELETE_CHAR
                || (value >= ZERO_WIDTH_SPACE && value <= ZERO_WIDTH_NON_JOINER)
                || value == ZERO_WIDTH_NO_BREAK_SPACE;
    }
}
