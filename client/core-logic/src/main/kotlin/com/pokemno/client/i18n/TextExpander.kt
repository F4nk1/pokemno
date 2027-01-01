package com.pokemno.client.i18n

import com.pokemno.client.constants.Gender

/**
 * Session-scoped placeholder context mirroring backend/internal/gamedata/text
 * StringVars + DynamicPlaceholders (no mutable globals).
 */
data class TextContext(
    val playerName: String = "",
    val playerGender: Gender = Gender.MALE,
    val rivalName: String = "",
    val strVar1: String = "",
    val strVar2: String = "",
    val strVar3: String = "",
    val strVar4: String = "",
    val dynamicSlots: List<String> = List(DYNAMIC_PLACEHOLDER_SLOTS) { "" },
    val extraTokens: Map<String, String> = emptyMap(),
) {
    init {
        require(dynamicSlots.size <= DYNAMIC_PLACEHOLDER_SLOTS) {
            "dynamicSlots size must be <= $DYNAMIC_PLACEHOLDER_SLOTS, got ${dynamicSlots.size}"
        }
    }

    companion object {
        const val DYNAMIC_PLACEHOLDER_SLOTS = 8
    }
}

/**
 * UTF-8 placeholder expander and PBH dialogue paginator matching
 * backend/internal/gamedata/text/string_util.go and dynamic_placeholder_text_util.go.
 */
object TextExpander {
    private const val MAX_RECURSION_DEPTH = 8

    fun expand(source: String, context: TextContext): String =
        expandDepth(source, context, 0)

    /**
     * Splits a PBH script/dialogue string on page breaks (`\p` or `\f`) and normalizes
     * PBH line continuations (`\l` or `\v`) into standard `\n` line breaks.
     */
    fun splitDialoguePages(text: String): List<String> {
        if (text.isEmpty()) return listOf("")
        val normalized = text
            .replace("\\p", "\u000C")
            .replace("\\n", "\n")
            .replace("\\l", "\n")
            .replace('\u000B', '\n')
        return normalized.split('\u000C')
    }

    private fun expandDepth(src: String, ctx: TextContext, depth: Int): String {
        if (depth >= MAX_RECURSION_DEPTH || '{' !in src) {
            return src
        }
        val out = StringBuilder(src.length)
        var i = 0
        while (i < src.length) {
            if (src[i] == '{') {
                val close = src.indexOf('}', startIndex = i + 1)
                if (close != -1) {
                    val token = src.substring(i + 1, close)
                    val replacement = resolveToken(token, ctx)
                    if (replacement != null) {
                        out.append(expandDepth(replacement, ctx, depth + 1))
                        i = close + 1
                        continue
                    }
                }
            }
            out.append(src[i])
            i++
        }
        return out.toString()
    }

    private fun resolveToken(token: String, ctx: TextContext): String? {
        ctx.extraTokens[token]?.let { return it }

        if (token.startsWith("DYNAMIC ")) {
            val idx = token.removePrefix("DYNAMIC ").toIntOrNull()
            if (idx != null && idx in 0 until TextContext.DYNAMIC_PLACEHOLDER_SLOTS) {
                return ctx.dynamicSlots.getOrElse(idx) { "" }
            }
        }

        val isMale = ctx.playerGender == Gender.MALE
        return when (token) {
            "PLAYER" -> ctx.playerName
            "RIVAL" -> ctx.rivalName.ifEmpty { if (isMale) "Aura" else "Bruno" }
            "STR_VAR_1" -> ctx.strVar1
            "STR_VAR_2" -> ctx.strVar2
            "STR_VAR_3" -> ctx.strVar3
            "STR_VAR_4" -> ctx.strVar4
            "KUN" -> ""
            "CHAN" -> ""
            "VERSION" -> "Esmeralda"
            "AQUA" -> "Aqua"
            "MAGMA" -> "Magma"
            "ARCHIE" -> "ARCHIE"
            "MAXIE" -> "MAXIE"
            "KYOGRE" -> "Kyogre"
            "GROUDON" -> "Groudon"
            "REGION" -> "Hoenn"
            "POKEBLOCK" -> "POKéCUBO"
            // Spanish gender placeholders from PBH src/string_util.c:488-551
            "OA" -> if (isMale) "o" else "a"
            "A" -> if (isMale) "" else "a"
            "ElLa" -> if (isMale) "El" else "La"
            "ELLA" -> if (isMale) "el" else "la"
            "ITA" -> if (isMale) "" else "ita"
            "ITOITA" -> if (isMale) "ito" else "ita"
            "EA" -> if (isMale) "e" else "a"
            "COLOR_PLAYER" -> if (isMale) "{COLOR BLUE}" else "{COLOR RED}"
            "COLOR_RIVAL" -> if (isMale) "{COLOR RED}" else "{COLOR BLUE}"
            else -> null
        }
    }
}
