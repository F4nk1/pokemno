package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.NinePatchInsets
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/**
 * Vector Battle Bag overlay driven by `themes.json` (`hoenn_backpack`, `trainer_purse`, `poke_case`)
 * with hover/lift/tick feedback on all pocket tabs and item rows.
 */
internal object BattleBagOverlay {
    fun filterItemsForPocket(
        bag: List<Pokemno.ItemView>,
        pocketId: String,
        isWild: Boolean,
    ): List<Pokemno.ItemView> = bag.filter { it.quantity > 0 }.filter { it ->
        when (pocketId) {
            "balls" -> isWild && it.isBall
            "battle_stat" -> it.category == "battle_stat" || it.battleStatBoost.isNotBlank()
            "berries" -> it.category == "berries" && it.usableInBattle
            else -> it.usableInBattle && !it.isBall && it.category != "battle_stat" && it.battleStatBoost.isBlank() && it.category != "berries"
        }
    }

    fun build(
        skin: Skin,
        uiAssets: UiAssetRegistry,
        audio: AudioManager,
        tooltips: FloatingTooltipOverlay,
        unifiedThemeId: String,
        bagStyleId: String,
        activePocket: String,
        bag: List<Pokemno.ItemView>,
        isWild: Boolean,
        canCatch: Boolean,
        focusedItemIndex: Int = 0,
        onPocketChanged: (String) -> Unit,
        onSelectItem: (Pokemno.ItemView) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val manifest = uiAssets.themeManifest()
        val themeSpec = manifest.themeById(unifiedThemeId)
        val style = manifest.bagById(bagStyleId)
        val accent = Color.valueOf(style.accentHex)
        val textCol = Color.valueOf(style.textHex)
        val panelBg = Color.valueOf(style.panelBgHex)

        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.42f))
        }

        val win = Table().apply {
            background = uiAssets.svgNinePatch(themeSpec.dialogBoxSvg, 64, 32, NinePatchInsets(10, 10, 10, 10))
                ?: skin.getDrawable("slate-window")
            pad(12f, 16f, 14f, 16f)
        }

        val header = Table()
        header.add(Label("MOCHILA · ${style.displayName.uppercase()}", skin, if (themeSpec.id == "cyberpunk") "pixel-holo-header" else "pixel-medium").apply {
            if (themeSpec.id != "cyberpunk") color = accent
        }).expandX().left()
        header.add(
            BattleTargetPicker.buildBackButton(uiAssets, audio, themeSpec) {
                tooltips.hide()
                onClose()
            },
        ).size(38f, 30f).padLeft(10f)
        win.add(header).expandX().fillX().padBottom(10f).row()

        val body = Table()

        // Left: Vector SVG bag art + 4 clickable pocket buttons with hover fx
        val leftCol = Table().apply {
            background = UiTheme.solidDrawable(Color(panelBg.r, panelBg.g, panelBg.b, 0.92f))
            pad(10f)
            top()
        }
        uiAssets.svgTexture(style.bagSvg, 96, 96)?.let { bagTex ->
            leftCol.add(Image(bagTex).apply { setScaling(Scaling.fit) }).size(92f).padBottom(10f).row()
        }
        style.pockets.forEach { pocket ->
            val locked = pocket.id == "balls" && !isWild
            val count = filterItemsForPocket(bag, pocket.id, isWild).sumOf { it.quantity }
            val isAct = pocket.id == activePocket
            val idleBg = UiTheme.roundedPanel(
                if (isAct) accent else Color(0.14f, 0.17f, 0.20f, 0.92f),
                if (isAct) Color.WHITE else Color(0.35f, 0.40f, 0.44f, 0.70f),
                4, 1,
            )
            val hoverBg = UiTheme.roundedPanel(
                if (isAct) accent else Color(0.24f, 0.29f, 0.34f, 0.96f),
                Color.valueOf("FEF08A"),
                4, 1,
            )
            val pBtn = Table().apply {
                background = idleBg
                pad(5f, 8f, 5f, 8f)
                if (locked) color.a = 0.45f
            }
            uiAssets.svgTexture(pocket.iconSvg, 24, 24)?.let { icTex ->
                pBtn.add(Image(icTex).apply { setScaling(Scaling.fit) }).size(22f).padRight(6f)
            }
            val labelTxt = if (pocket.id == "balls" && isWild && !canCatch) "${pocket.label} (Bloq.)" else pocket.label
            pBtn.add(Label(labelTxt, skin, "pixel-tiny").apply {
                color = if (isAct) Color.valueOf("1F1B18") else textCol
            }).expandX().left()
            pBtn.add(Label("x$count", skin, "pixel-tiny").apply {
                color = if (isAct) Color.valueOf("1F1B18") else UiTheme.gold
            }).right()

            val wrapped = BattleUiWidgets.attachHoverFx(
                card = pBtn,
                audio = audio,
                idleBg = idleBg,
                hoverBg = hoverBg,
                disabled = locked,
                initiallyFocused = false,
                onClick = {
                    audio.playSfx("blip", 0.68f)
                    tooltips.hide()
                    onPocketChanged(pocket.id)
                },
            )
            leftCol.add(wrapped).width(168f).height(34f).padBottom(5f).row()
        }
        body.add(leftCol).width(190f).height(280f).top().padRight(12f)

        // Right: Items list for active pocket
        val items = filterItemsForPocket(bag, activePocket, isWild)
        val grid = Table().apply { top().left() }
        if (items.isEmpty()) {
            grid.add(Label("Este bolsillo está vacío.", skin, if (themeSpec.isLightHud) "pixel-dark-small" else "pixel-small").apply {
                color = if (themeSpec.isLightHud) Color.valueOf(themeSpec.mutedTextHex) else UiTheme.textMuted
            }).pad(20f)
        } else {
            val rowIdleBg = skin.getDrawable("battle-btn")
            val rowHoverBg = skin.getDrawable("battle-btn-hover")
            items.forEachIndexed { idx, item ->
                val isFocused = idx == focusedItemIndex
                val chevron = Label("▸", skin, "pixel-tiny").apply { color = Color.valueOf("FEF08A") }
                val row = Table().apply {
                    background = rowIdleBg
                    pad(6f, 10f, 6f, 10f)
                }
                row.add(chevron).width(10f).padRight(2f)
                UiTheme.itemIcon(item.itemId)?.let { tex ->
                    row.add(Image(tex).apply { setScaling(Scaling.fit) }).size(28f).padRight(8f)
                }
                val textColTable = Table()
                textColTable.add(Label(item.name, skin, "pixel-small").apply { color = Color.WHITE }).left().row()
                val tag = when {
                    item.isBall && item.catchMult > 0f -> "Ratio ${item.catchMult}×"
                    item.isRevive -> "Revivir"
                    item.ppRestore > 0 -> if (item.ppAll) "+PP Todos" else "+PP (1 Mov.)"
                    item.battleStatBoost.isNotBlank() -> "Potenciador"
                    else -> "Curación / Estado"
                }
                textColTable.add(Label(tag, skin, "tiny").apply { color = UiTheme.textMuted }).left()
                row.add(textColTable).expandX().left()
                row.add(Label("×${item.quantity}", skin, "pixel-medium").apply { color = UiTheme.gold }).right()

                val wrapped = BattleUiWidgets.attachHoverFx(
                    card = row,
                    audio = audio,
                    idleBg = rowIdleBg,
                    hoverBg = rowHoverBg,
                    initiallyFocused = isFocused,
                    chevron = chevron,
                    onEnter = {
                        val tip = FloatingTooltipOverlay.buildPaperCard(skin, 240f) { inner ->
                            inner.add(Label(item.name, skin, "paper-bold")).row()
                            if (item.isBall && item.catchMult > 0f) {
                                inner.add(Label("Ratio de captura: ${item.catchMult}×", skin, "paper-bold")).row()
                            }
                            if (item.description.isNotBlank()) {
                                inner.add(Label(item.description, skin, "paper").apply { setWrap(true) }).width(228f)
                            }
                        }
                        tooltips.showLeftOf(row, tip)
                    },
                    onExit = { toActor ->
                        if (toActor == null || !toActor.isDescendantOf(row)) tooltips.hideIfAnchor(row)
                    },
                    onClick = {
                        tooltips.hide()
                        audio.playSfx("click", 0.75f)
                        onSelectItem(item)
                    },
                )
                grid.add(wrapped).width(385f).height(46f).padBottom(5f).row()
            }
        }
        body.add(ModalChrome.scrollable(grid, skin)).size(406f, 280f).top()

        win.add(body)
        overlay.add(win).center()
        return overlay
    }
}
