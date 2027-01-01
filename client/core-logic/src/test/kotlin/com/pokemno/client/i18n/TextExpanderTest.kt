package com.pokemno.client.i18n

import com.pokemno.client.constants.Gender
import org.junit.Assert.assertEquals
import org.junit.Test

class TextExpanderTest {

    @Test
    fun expandsSpanishGenderAndDynamicPlaceholdersPreservingControlCodes() {
        val maleCtx = TextContext(
            playerName = "Red",
            playerGender = Gender.MALE,
            strVar1 = "Treecko",
            dynamicSlots = listOf("42", "", "", "", "", "", "", ""),
        )
        val femaleCtx = maleCtx.copy(playerName = "Aura", playerGender = Gender.FEMALE)

        val template = "¡Bienvenid{OA}, {PLAYER}{KUN}! {ElLa} entrenad{OA}r ganó {DYNAMIC 0} con {STR_VAR_1}.{PAUSE 10}"
        assertEquals(
            "¡Bienvenido, Red! El entrenador ganó 42 con Treecko.{PAUSE 10}",
            TextExpander.expand(template, maleCtx),
        )
        assertEquals(
            "¡Bienvenida, Aura! La entrenadar ganó 42 con Treecko.{PAUSE 10}",
            TextExpander.expand(template, femaleCtx),
        )
    }

    @Test
    fun expandsBattleTokensAndSplitsPbhDialoguePages() {
        val ctx = TextContext(
            extraTokens = mapOf(
                "B_ATK_NAME_WITH_PREFIX" to "Pikachu",
                "B_CURRENT_MOVE" to "Rayo",
            ),
        )
        val raw = "¡{B_ATK_NAME_WITH_PREFIX} usó\\n{B_CURRENT_MOVE}!\\p¡Es muy eficaz!\\l¡Enhorabuena!"
        val expanded = TextExpander.expand(raw, ctx)
        val pages = TextExpander.splitDialoguePages(expanded)

        assertEquals(2, pages.size)
        assertEquals("¡Pikachu usó\nRayo!", pages[0])
        assertEquals("¡Es muy eficaz!\n¡Enhorabuena!", pages[1])
    }
}
