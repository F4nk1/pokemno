package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.ui.EffBadge
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/**
 * R10: Theme-synchronized Floating Party Selector & Move Scouting Gadget.
 * Enforces **strict two-step selection** via [TwoStepSelectionState]:
 * - 1st click / 1st Enter arms a Pokémon and pins its Move Scout panel with an explicit CONFIRM state.
 * - 2nd click on that same Pokémon / 2nd Enter confirms sending it out or applying the Battle Bag item.
 * - Uses canonical 2:1 PBH pixel Type Badges (`BattleUiWidgets.typeBadge`) on both list rows and scout card.
 */
internal object BattlePartyGadget {
    fun build(
        skin: Skin,
        assets: AssetStore,
        uiAssets: UiAssetRegistry,
        audio: AudioManager,
        themeId: String,
        party: List<Pokemno.PokemonView>,
        activeMonId: String,
        opponentTypes: List<String>,
        forced: Boolean,
        itemTarget: Pokemno.ItemView? = null,
        selection: TwoStepSelectionState,
        onSelectionChanged: () -> Unit,
        onConfirmMon: (Pokemno.PokemonView) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val spec = uiAssets.themeManifest().themeById(themeId)
        val isCyber = spec.id == "cyberpunk"
        val isLight = spec.isLightParty
        val useGradientHp = spec.hpBarStyle == "gradient"
        val accent = Color.valueOf(spec.accentHex)
        val bodyInk = Color.valueOf(spec.bodyTextHex)
        val mutedInk = Color.valueOf(spec.mutedTextHex)
        val slotTextStyle = if (isLight) "pixel-dark-small" else "pixel-small"
        val slotTinyStyle = if (isLight) "pixel-dark-tiny" else "pixel-tiny"

        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.34f))
        }

        val frameBg = uiAssets.svgNinePatch(spec.partyFrameSvg, 64, 96, spec.frameInsets)
            ?: skin.getDrawable("slate-window")
        val slotIdleBg = uiAssets.svgNinePatch(spec.partySlotSvg, 64, 24, spec.slotInsets)
            ?: skin.getDrawable("slate-slot")
        val slotHoverBg = uiAssets.svgNinePatch(spec.partySlotHoverSvg, 64, 24, spec.slotInsets)
            ?: slotIdleBg
        val slotSelectedBg = uiAssets.svgNinePatch(spec.partySlotSelectedSvg, 64, 24, spec.slotInsets)
            ?: slotHoverBg

        val scoutHolder = Table().apply { top().left() }

        fun renderScoutCard(mon: Pokemno.PokemonView?, isArmed: Boolean) {
            scoutHolder.clear()
            if (mon == null) return
            val card = Table().apply {
                background = uiAssets.svgNinePatch(spec.partyFrameSvg, 64, 96, spec.frameInsets)
                    ?: skin.getDrawable("hud-pill")
                pad(14f, 16f, 14f, 16f)
            }
            val top = Table()
            assets.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)?.let { tex ->
                top.add(Image(tex).apply { setScaling(Scaling.fit) }).size(34f).padRight(8f)
            }
            val nameBox = Table()
            nameBox.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}", skin, if (isLight) "pixel-dark" else "pixel-medium").apply {
                color = if (mon.isShiny) (if (isLight) Color.valueOf("B45309") else UiTheme.gold) else bodyInk
            }).left().row()
            val typesRow = Table()
            mon.typesList.forEach { t ->
                typesRow.add(BattleUiWidgets.typeBadge(skin, t, compact = false)).padRight(4f)
            }
            nameBox.add(typesRow).left().padTop(2f)
            top.add(nameBox).expandX().left()
            card.add(top).expandX().fillX().padBottom(6f).row()

            val subLabel = if (isArmed) "SELECCIONADO · CLIC / [ENTER] PARA CONFIRMAR" else "MOVIMIENTOS (vs. rival)"
            card.add(Label(subLabel, skin, if (isLight) "pixel-dark-tiny" else "pixel-tiny").apply {
                color = if (isArmed) (if (isLight) Color.valueOf("B45309") else UiTheme.gold) else accent
            }).left().padBottom(4f).row()

            if (mon.movesList.isEmpty()) {
                card.add(Label("Sin movimientos registrados.", skin, slotTinyStyle).apply { color = mutedInk }).left()
            } else {
                mon.movesList.forEach { mv ->
                    val eff = EffBadge.forMove(mv.category, mv.moveType, opponentTypes)
                    val mvRow = Table().apply {
                        background = UiTheme.solidDrawable(if (isLight) Color(0.88f, 0.94f, 0.98f, 0.65f) else Color(0f, 0f, 0f, 0.28f))
                        pad(3f, 6f, 3f, 6f)
                    }
                    uiAssets.categoryIcon(mv.category)?.let { tex ->
                        mvRow.add(Image(tex).apply { setScaling(Scaling.fit) }).size(14f).padRight(5f)
                    }
                    mvRow.add(Label(mv.name, skin, slotTinyStyle).apply { color = bodyInk }).expandX().left()
                    mvRow.add(BattleUiWidgets.typeBadge(skin, mv.moveType, compact = true)).padRight(4f)
                    mvRow.add(Table().apply {
                        background = UiTheme.pillDrawable(Color(eff.color.r, eff.color.g, eff.color.b, if (isLight) 0.20f else 0.24f), eff.color)
                        pad(0f, 5f, 0f, 5f)
                        add(Label(eff.label, skin, "tiny").apply {
                            color = if (isLight && eff.label.contains("Eficaz")) Color.valueOf("334155") else eff.color
                        })
                    }).padRight(5f)
                    mvRow.add(Label("${mv.pp}/${mv.maxPp}", skin, slotTinyStyle).apply {
                        color = if (mv.pp <= 0) Color.valueOf("B91C1C") else mutedInk
                    }).right()
                    card.add(mvRow).width(292f).padBottom(3f).row()
                }
            }
            if (mon.heldItemName.isNotBlank()) {
                card.add(Label("Objeto: ${mon.heldItemName}", skin, slotTinyStyle).apply {
                    color = if (isLight) Color.valueOf("B45309") else UiTheme.gold
                }).left().padTop(4f)
            }
            scoutHolder.add(card).width(326f).top()
        }

        val gadget = Table().apply {
            background = frameBg
            pad(14f, 18f, 16f, 18f)
        }
        val titleText = when {
            itemTarget != null -> "USAR ${itemTarget.name.uppercase()}"
            forced -> "ELIGE RELEVO"
            else -> "EQUIPO"
        }
        val header = Table()
        header.add(Label(titleText, skin, if (isCyber) "pixel-holo-header" else "pixel-outlined").apply {
            color = if (isCyber) Color.WHITE else Color.valueOf(spec.headerTextHex)
        }).expandX().left()
        if (!forced) {
            header.add(BattleTargetPicker.buildBackButton(uiAssets, audio, spec, onClose)).size(34f, 28f).padLeft(8f)
        }
        gadget.add(header).width(382f).padBottom(4f).row()

        val hintText = if (selection.armedIndex != null) {
            "Haz clic otra vez o pulsa [Enter] para confirmar · [Esc] cancelar"
        } else {
            "1er clic/[Enter]: seleccionar y ver ataques · 2º clic: confirmar"
        }
        gadget.add(Label(hintText, skin, slotTinyStyle).apply {
            color = if (selection.armedIndex != null) (if (isLight) Color.valueOf("B45309") else UiTheme.gold) else mutedInk
        }).left().padBottom(8f).row()

        val slotsCol = Table()
        party.forEachIndexed { idx, mon ->
            val isCurrent = mon.id == activeMonId
            val isFainted = mon.hp <= 0
            val eligible = if (itemTarget != null) {
                when {
                    itemTarget.isRevive -> isFainted
                    itemTarget.ppRestore > 0 -> !isFainted && mon.movesList.any { it.pp < it.maxPp }
                    else -> !isFainted && (mon.hp < mon.maxHp || (mon.status.isNotBlank() && mon.status != "none"))
                }
            } else {
                !isCurrent && !isFainted
            }
            val isArmed = selection.armedIndex == idx
            val isFocused = selection.focusedIndex == idx
            val idleBg = if (isArmed) slotSelectedBg else slotIdleBg
            val hoverBg = if (isArmed) slotSelectedBg else slotHoverBg

            val chevron = Label(if (isArmed) "★" else "▸", skin, slotTextStyle).apply {
                color = if (isArmed) (if (isLight) Color.valueOf("B45309") else UiTheme.gold) else accent
            }

            val slotCard = Table().apply {
                background = idleBg
                pad(5f, 10f, 5f, 10f)
                if (!eligible) color.a = if (isCurrent) 0.90f else 0.56f
            }
            slotCard.add(chevron).width(14f).padRight(2f)

            val iconTex = assets.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)
            if (iconTex != null) {
                slotCard.add(Image(iconTex).apply {
                    setScaling(Scaling.fit)
                    if (isFainted) color = Color(0.35f, 0.35f, 0.35f, 0.7f)
                }).size(34f).padRight(8f)
            }

            val info = Table()
            val topLine = Table()
            topLine.add(Label(mon.nickname.ifBlank { mon.name }, skin, slotTextStyle).apply {
                color = when {
                    mon.isShiny -> if (isLight) Color.valueOf("B45309") else UiTheme.gold
                    isFainted -> Color.valueOf("B91C1C")
                    else -> bodyInk
                }
            }).left()
            topLine.add(Label(" Nv.${mon.level}", skin, slotTinyStyle).apply { color = mutedInk }).left()
            if (isCurrent) topLine.add(Label(" [ACT.]", skin, "tiny").apply { color = accent }).padLeft(3f)
            else if (isFainted) topLine.add(Label(" [DEB.]", skin, "tiny").apply { color = Color.valueOf("B91C1C") }).padLeft(3f)
            UiTheme.statusBadge(mon.status)?.let { (code, col) ->
                topLine.add(Table().apply {
                    background = UiTheme.pillDrawable(col)
                    pad(0f, 4f, 0f, 4f)
                    add(Label(code, skin, "tiny").apply { color = Color.WHITE })
                }).padLeft(4f)
            }
            topLine.add().expandX()
            // Canonical 2:1 PBH pixel Type Badges (36x18)
            mon.typesList.take(2).forEach { t ->
                topLine.add(BattleUiWidgets.typeBadge(skin, t, compact = true)).padLeft(3f)
            }
            info.add(topLine).expandX().fillX().row()

            val ratio = if (mon.maxHp > 0) (mon.hp.toFloat() / mon.maxHp.toFloat()).coerceIn(0f, 1f) else 0f
            val hpRow = Table().apply { padTop(3f) }
            hpRow.add(BattleUiWidgets.hpBar(ratio, 165f, 8f, useGradientHp, uiAssets)).padRight(8f)
            hpRow.add(Label("${mon.hp}/${mon.maxHp}", skin, slotTinyStyle).apply { color = bodyInk })
            if (isArmed) {
                hpRow.add().expandX()
                hpRow.add(Table().apply {
                    background = UiTheme.roundedPanel(Color.valueOf("D97706"), Color.valueOf("FEF08A"), 3, 1)
                    pad(1f, 5f, 1f, 5f)
                    add(Label(if (itemTarget != null) "USAR?" else "ENVIAR?", skin, "pixel-tiny").apply { color = Color.WHITE })
                }).right()
            }
            info.add(hpRow).expandX().fillX().left()
            slotCard.add(info).expandX().fillX()

            val wrapped = BattleUiWidgets.attachHoverFx(
                card = slotCard,
                audio = audio,
                idleBg = idleBg,
                hoverBg = hoverBg,
                disabled = false, // allow hovering fainted/active mon to scout moves!
                initiallyFocused = isFocused || isArmed,
                chevron = chevron,
                onEnter = {
                    selection.onHover(idx)
                    // Keep scout pinned to armed mon unless hovering another
                    renderScoutCard(mon, isArmed = selection.armedIndex == idx)
                },
                onExit = {
                    val pinned = selection.armedIndex?.let { party.getOrNull(it) }
                    if (pinned != null) renderScoutCard(pinned, isArmed = true)
                },
                onClick = {
                    val confirmed = selection.onPrimaryInteract(idx, eligible)
                    if (confirmed) {
                        audio.playSfx("click", 0.8f)
                        onConfirmMon(mon)
                    } else {
                        audio.playSfx("blip", if (eligible) 0.72f else 0.35f)
                        onSelectionChanged()
                    }
                },
            )
            slotsCol.add(wrapped).width(382f).height(56f).padBottom(5f).row()
        }
        gadget.add(slotsCol).row()

        val layout = Table()
        layout.add(gadget).top().padRight(12f)
        layout.add(scoutHolder).top().padTop(8f)
        overlay.add(layout).center()

        val initialScoutIdx = (selection.armedIndex ?: selection.focusedIndex).coerceIn(0, (party.size - 1).coerceAtLeast(0))
        renderScoutCard(party.getOrNull(initialScoutIdx), isArmed = selection.armedIndex == initialScoutIdx)
        return overlay
    }
}
