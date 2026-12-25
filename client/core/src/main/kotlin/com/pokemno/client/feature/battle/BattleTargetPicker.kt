package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.ui.BattleThemeSpec
import com.pokemno.client.ui.NinePatchInsets
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/**
 * Reusable theme-aware pixel target picker supporting:
 * 1) Move-slot picking (for single-move PP items like Ether / Max Ether / Leppa Berry), and
 * 2) Multi-combatant slot picking (ready for Doubles / Triples per R13 #2).
 */
internal object BattleTargetPicker {
    fun buildMovePicker(
        skin: Skin,
        uiAssets: UiAssetRegistry,
        audio: AudioManager,
        themeSpec: BattleThemeSpec,
        mon: Pokemno.PokemonView,
        itemName: String,
        focusedIndex: Int,
        onPickMove: (Int) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.03f, 0.04f, 0.06f, 0.42f))
        }
        val frame = Table().apply {
            background = uiAssets.svgNinePatch(themeSpec.dialogBoxSvg, 64, 32, NinePatchInsets(10, 10, 10, 10))
                ?: skin.getDrawable("panel")
            pad(12f, 16f, 14f, 16f)
        }
        val header = Table()
        val headerStyle = if (themeSpec.id == "cyberpunk") "pixel-holo-header" else "pixel-small"
        header.add(Label("$itemName · Elige movimiento de ${mon.nickname.ifBlank { mon.name }}", skin, headerStyle).apply {
            if (themeSpec.id != "cyberpunk") color = UiTheme.gold
        }).expandX().left().padRight(10f)
        header.add(buildBackButton(uiAssets, audio, themeSpec, onClose)).size(38f, 30f)
        frame.add(header).expandX().fillX().padBottom(10f).row()

        val grid = Table()
        mon.movesList.forEachIndexed { idx, mv ->
            val isFull = mv.pp >= mv.maxPp
            val (pHex, lHex, dHex) = UiTheme.typePalette(mv.moveType)
            val tokens = mapOf("TYPE_PRIMARY" to pHex, "TYPE_LIGHT" to lHex, "TYPE_DARK" to dHex)
            val idleBg = uiAssets.svgNinePatch("ui/battle/battle_btn_attack.svg", 64, 24, NinePatchInsets(10, 8, 6, 6), tokens)
                ?: skin.getDrawable("battle-btn")
            val hoverBg = uiAssets.svgNinePatch("ui/battle/battle_btn_attack_hover.svg", 64, 24, NinePatchInsets(10, 8, 6, 6), tokens)
                ?: skin.getDrawable("battle-btn-hover")

            val chevron = Label("▸", skin, "pixel-dark").apply { color = Color.valueOf("B45309") }
            val card = Table().apply {
                background = idleBg
                pad(6f, 12f, 6f, 10f)
                if (isFull) color.a = 0.52f
            }
            card.add(chevron).padRight(3f)
            card.add(Label("[${idx + 1}] ${mv.name}", skin, "pixel-dark-small")).expandX().left()
            uiAssets.categoryIcon(mv.category)?.let { tex ->
                card.add(Image(tex).apply { setScaling(Scaling.fit) }).size(16f).padRight(4f)
            }
            card.add(BattleUiWidgets.typeBadge(skin, mv.moveType, compact = true)).padRight(6f)
            card.add(Label("PP ${mv.pp}/${mv.maxPp}", skin, "pixel-dark-tiny").apply {
                color = if (isFull) Color.valueOf("6B7280") else Color.valueOf("15803D")
            }).right()

            val wrapped = BattleUiWidgets.attachHoverFx(
                card = card,
                audio = audio,
                idleBg = idleBg,
                hoverBg = hoverBg,
                disabled = isFull,
                initiallyFocused = idx == focusedIndex && !isFull,
                chevron = chevron,
                onClick = { onPickMove(mv.slot) },
            )
            grid.add(wrapped).width(310f).height(46f).pad(4f)
            if (idx % 2 == 1) grid.row()
        }
        frame.add(grid)
        overlay.add(frame).center()
        return overlay
    }

    /** Multi-battle target picker ready for Doubles / Triples (R13 #2). */
    fun buildCombatantPicker(
        skin: Skin,
        uiAssets: UiAssetRegistry,
        audio: AudioManager,
        themeSpec: BattleThemeSpec,
        title: String,
        candidates: List<CombatantSlot>,
        focusedIndex: Int,
        onPick: (CombatantSlot) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.03f, 0.04f, 0.06f, 0.42f))
        }
        val frame = Table().apply {
            background = uiAssets.svgNinePatch(themeSpec.dialogBoxSvg, 64, 32, NinePatchInsets(10, 10, 10, 10))
                ?: skin.getDrawable("panel")
            pad(12f, 16f, 14f, 16f)
        }
        val header = Table()
        val headerStyle = if (themeSpec.id == "cyberpunk") "pixel-holo-header" else "pixel-small"
        header.add(Label(title, skin, headerStyle)).expandX().left().padRight(10f)
        header.add(buildBackButton(uiAssets, audio, themeSpec, onClose)).size(38f, 30f)
        frame.add(header).expandX().fillX().padBottom(10f).row()

        val row = Table()
        val idleBg = skin.getDrawable("battle-btn")
        val hoverBg = skin.getDrawable("battle-btn-hover")
        candidates.forEachIndexed { idx, slot ->
            val btn = Table().apply {
                background = idleBg
                pad(8f, 14f, 8f, 14f)
            }
            btn.add(Label("[${idx + 1}] ${slot.mon.nickname.ifBlank { slot.mon.name }} Nv.${slot.mon.level}", skin, "pixel-small")).row()
            val hpPct = if (slot.mon.maxHp > 0) (slot.mon.hp * 100 / slot.mon.maxHp) else 0
            btn.add(Label("PS: $hpPct%", skin, "pixel-tiny").apply { color = UiTheme.hpColor(hpPct / 100f) })
            val wrapped = BattleUiWidgets.attachHoverFx(
                card = btn,
                audio = audio,
                idleBg = idleBg,
                hoverBg = hoverBg,
                initiallyFocused = idx == focusedIndex,
                onClick = { onPick(slot) },
            )
            row.add(wrapped).width(190f).height(56f).pad(4f)
        }
        frame.add(row)
        overlay.add(frame).center()
        return overlay
    }

    fun buildBackButton(
        uiAssets: UiAssetRegistry,
        audio: AudioManager,
        themeSpec: BattleThemeSpec? = null,
        onClick: () -> Unit,
    ): Actor {
        val idleSvg = themeSpec?.backBtnSvg ?: "ui/battle/battle_btn_back.svg"
        val hoverSvg = themeSpec?.backBtnHoverSvg ?: "ui/battle/battle_btn_back_hover.svg"
        return BattleUiWidgets.buildHoverIconButton(
            uiAssets = uiAssets,
            audio = audio,
            idleSvg = idleSvg,
            hoverSvg = hoverSvg,
            w = 48,
            h = 40,
            onClick = onClick,
        )
    }
}
