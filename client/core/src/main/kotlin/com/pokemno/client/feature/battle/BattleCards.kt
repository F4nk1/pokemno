package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.NinePatchInsets
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/**
 * R04, R05, R13 #2: Theme-synchronized SVG HUD cards with exact 2:1 PBH pixel Type Badges
 * (`BattleUiWidgets.typeBadge`), outlined gradient/threshold HP bars, live stat-stage badges,
 * and upgraded Pokéball party trays.
 */
internal object BattleCards {
    fun typeColorFromConst(moveType: String): Color {
        val clean = moveType.removePrefix("TYPE_").lowercase()
        return when (clean) {
            "fire" -> Color.valueOf("F97316")
            "water" -> Color.valueOf("38BDF8")
            "grass" -> Color.valueOf("22C55E")
            "electric" -> Color.valueOf("FACC15")
            "ice" -> Color.valueOf("67E8F9")
            "fighting" -> Color.valueOf("EF4444")
            "poison" -> Color.valueOf("A855F7")
            "ground" -> Color.valueOf("D97706")
            "flying" -> Color.valueOf("93C5FD")
            "psychic" -> Color.valueOf("EC4899")
            "bug" -> Color.valueOf("84CC16")
            "rock" -> Color.valueOf("B45309")
            "ghost" -> Color.valueOf("7C3AED")
            "dragon" -> Color.valueOf("6366F1")
            "dark" -> Color.valueOf("475569")
            "steel" -> Color.valueOf("CBD5E1")
            "fairy" -> Color.valueOf("F472B6")
            else -> Color(0.95f, 0.96f, 0.98f, 1f)
        }
    }

    fun updateRouteBadge(skin: Skin, holder: Table, state: Pokemno.BattleState) {
        holder.clear()
        val (icon, text, color) = when {
            state.kind == Pokemno.BattleKind.BATTLE_KIND_TRAINER ->
                Triple("sword", "${state.trainerName} · ${state.opponentRemaining} rest.", UiTheme.amber)
            state.kind == Pokemno.BattleKind.BATTLE_KIND_PVP ->
                Triple("users", state.trainerName.ifBlank { "Duelo PvP" }, UiTheme.blue)
            state.shinyClauseActive ->
                Triple("sparkle", "Cláusula Shiny · Captura activa", UiTheme.gold)
            state.routeLocked ->
                Triple("lock", "Ruta agotada · Solo Shiny", UiTheme.crimson)
            else ->
                Triple("unlock", "1er encuentro · Captura libre", UiTheme.accentHover)
        }
        val pill = Table().apply {
            background = skin.getDrawable("hud-pill")
            pad(5f, 10f, 5f, 10f)
        }
        UiTheme.iconImage(icon, color)?.let { pill.add(it).size(14f).padRight(6f) }
        pill.add(Label(text, skin, "pixel-tiny").apply { this.color = color })
        holder.add(pill).right().row()

        val fieldChips = Table().apply { padTop(5f) }
        val weatherLabel = when (state.weather) {
            "sun" -> "Sol" to UiTheme.amber
            "rain" -> "Lluvia" to UiTheme.blue
            "sand" -> "Arena" to Color.valueOf("D97706")
            "hail" -> "Nieve" to Color.valueOf("67E8F9")
            else -> null
        }
        weatherLabel?.let { (lbl, col) ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(col.r, col.g, col.b, 0.25f), col)
                pad(1f, 7f, 1f, 7f)
                add(Label(lbl, skin, "pixel-tiny").apply { this.color = col })
            }).padLeft(4f)
        }
        val terrainLabel = when (state.terrain) {
            "electric" -> "C. Eléctrico" to UiTheme.gold
            "grassy" -> "C. Hierba" to UiTheme.accentHover
            "psychic" -> "C. Psíquico" to UiTheme.violet
            "misty" -> "C. Niebla" to Color.valueOf("F472B6")
            else -> null
        }
        terrainLabel?.let { (lbl, col) ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(col.r, col.g, col.b, 0.25f), col)
                pad(1f, 7f, 1f, 7f)
                add(Label(lbl, skin, "pixel-tiny").apply { this.color = col })
            }).padLeft(4f)
        }
        state.playerHazardsList.forEach { hz ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(0.22f, 0.74f, 0.97f, 0.24f))
                pad(1f, 6f, 1f, 6f)
                add(Label("Tú: $hz", skin, "pixel-tiny").apply { this.color = UiTheme.blue })
            }).padLeft(4f)
        }
        state.opponentHazardsList.forEach { hz ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(0.94f, 0.27f, 0.27f, 0.24f))
                pad(1f, 6f, 1f, 6f)
                add(Label("Rival: $hz", skin, "pixel-tiny").apply { this.color = UiTheme.crimson })
            }).padLeft(4f)
        }
        if (fieldChips.children.size > 0) holder.add(fieldChips).right()
    }

    fun rebuildCardsForSlots(
        skin: Skin,
        gameState: GameState,
        assets: AssetStore,
        uiAssets: UiAssetRegistry,
        holder: Table,
        slots: List<CombatantSlot>,
        isPlayer: Boolean,
        state: Pokemno.BattleState?,
        tooltips: FloatingTooltipOverlay? = null,
        hpOverride: Int? = null,
        maxHpOverride: Int? = null,
        expOverride: Int? = null,
        expMaxOverride: Int? = null,
    ) {
        holder.clear()
        val compact = slots.size > 1
        slots.forEachIndexed { idx, slot ->
            val card = buildPokemonCard(
                skin = skin,
                gameState = gameState,
                uiAssets = uiAssets,
                mon = slot.mon,
                isPlayer = isPlayer,
                state = state,
                compact = compact,
                hpOverride = if (idx == 0 && hpOverride != null) hpOverride else slot.mon.hp,
                maxHpOverride = if (idx == 0 && maxHpOverride != null) maxHpOverride else slot.mon.maxHp,
                expOverride = if (idx == 0 && expOverride != null) expOverride else slot.mon.exp,
                expMaxOverride = if (idx == 0 && expMaxOverride != null) expMaxOverride else slot.mon.expToNext,
            )
            holder.add(card).expandX().fillX().padBottom(if (idx < slots.lastIndex) 4f else 0f).row()
        }

        if (!compact && slots.isNotEmpty()) {
            val activeMon = slots.first().mon
            val tray = buildPartyTray(skin, gameState, uiAssets, isPlayer, activeMon.id, state, tooltips)
            if (tray != null) holder.add(tray).padTop(4f).let { if (isPlayer) it.right() else it.left() }
        }
    }

    fun rebuildPokemonCard(
        skin: Skin,
        gameState: GameState,
        assets: AssetStore,
        uiAssets: UiAssetRegistry,
        holder: Table,
        mon: Pokemno.PokemonView,
        isPlayer: Boolean,
        state: Pokemno.BattleState?,
        tooltips: FloatingTooltipOverlay? = null,
        hpOverride: Int = mon.hp,
        maxHpOverride: Int = mon.maxHp,
        expOverride: Int = mon.exp,
        expMaxOverride: Int = mon.expToNext,
    ) {
        val dummySlot = CombatantSlot(if (isPlayer) "player" else "opponent", 0, mon, 0f, 0f, 0f)
        rebuildCardsForSlots(
            skin, gameState, assets, uiAssets, holder, listOf(dummySlot), isPlayer, state, tooltips,
            hpOverride, maxHpOverride, expOverride, expMaxOverride,
        )
    }

    private fun buildPokemonCard(
        skin: Skin,
        gameState: GameState,
        uiAssets: UiAssetRegistry,
        mon: Pokemno.PokemonView,
        isPlayer: Boolean,
        state: Pokemno.BattleState?,
        compact: Boolean,
        hpOverride: Int,
        maxHpOverride: Int,
        expOverride: Int,
        expMaxOverride: Int,
    ): Table {
        val spec = uiAssets.themeManifest().themeById(gameState.battleUiConfig.unifiedThemeId)
        val svgPath = if (isPlayer) spec.hudPlayerSvg else spec.hudEnemySvg
        val bg = uiAssets.svgNinePatch(svgPath, 64, 32, NinePatchInsets(10, 10, 8, 8))
            ?: skin.getDrawable(if (mon.isShiny) "card-gold" else "hud-pill")

        val isLight = spec.isLightHud
        val useGradientHp = spec.hpBarStyle == "gradient"
        val bodyInk = Color.valueOf(spec.bodyTextHex)
        val mutedInk = Color.valueOf(spec.mutedTextHex)
        val nameStyle = if (compact) (if (isLight) "pixel-dark-small" else "pixel-small") else (if (isLight) "pixel-dark" else "pixel-medium")
        val smallStyle = if (isLight) "pixel-dark-small" else "pixel-small"
        val tinyStyle = if (isLight) "pixel-dark-tiny" else "pixel-tiny"

        val card = Table().apply {
            background = bg
            pad(if (compact) 5f else 8f, if (isPlayer) 16f else 12f, if (compact) 5f else 8f, if (isPlayer) 12f else 16f)
        }

        // Row 1: Caught icon + Name + Gender + Shiny + Mega + Status + Held Item + Level
        val top = Table()
        if (!isPlayer && state != null && state.kind == Pokemno.BattleKind.BATTLE_KIND_WILD && state.alreadyCaught) {
            uiAssets.svgTexture("ui/battle/icon_pokeball_alive.svg", 16, 16)?.let { tex ->
                top.add(Image(tex).apply { setScaling(Scaling.fit) }).size(14f).padRight(5f)
            }
        }
        val nameTxt = if (isPlayer) mon.nickname.ifBlank { mon.name } else mon.name
        top.add(Label(nameTxt, skin, nameStyle).apply {
            color = if (mon.isShiny) (if (isLight) Color.valueOf("B45309") else UiTheme.gold) else bodyInk
        }).left()
        if (mon.gender == "male" || mon.gender == "female") {
            top.add(Label(if (mon.gender == "male") " ♂" else " ♀", skin, smallStyle).apply {
                color = if (mon.gender == "male") {
                    if (isLight) Color.valueOf("1D4ED8") else Color.valueOf("60A5FA")
                } else {
                    if (isLight) Color.valueOf("BE185D") else Color.valueOf("F472B6")
                }
            }).left()
        }
        if (mon.isShiny) top.add(Label(" ★", skin, tinyStyle).apply { color = if (isLight) Color.valueOf("B45309") else UiTheme.gold }).padLeft(2f)
        if (mon.isMega) UiTheme.iconImage("mega", Color.valueOf("7C3AED"))?.let { top.add(it).size(13f).padLeft(4f) }
        UiTheme.statusBadge(mon.status)?.let { (code, col) ->
            top.add(Table().apply {
                background = UiTheme.pillDrawable(col)
                pad(0f, 5f, 0f, 5f)
                add(Label(code, skin, "pixel-tiny").apply { color = Color.WHITE })
            }).padLeft(5f)
        }
        if (isPlayer && mon.heldItemId.isNotBlank()) {
            UiTheme.itemIcon(mon.heldItemId)?.let { tex ->
                top.add(Image(tex).apply { setScaling(Scaling.fit) }).size(16f).padLeft(5f)
            }
        }
        top.add().expandX()
        top.add(Label("Nv.${mon.level}", skin, smallStyle).apply { color = bodyInk }).right()
        card.add(top).expandX().fillX().padBottom(3f).row()

        // Row 2: Canonical 2:1 Type Badges + live stat-stage chips (on BOTH player and opponent cards!)
        val metaRow = Table()
        mon.typesList.forEach { t ->
            metaRow.add(BattleUiWidgets.typeBadge(skin, t, compact = false)).padRight(4f)
        }
        val stages = listOf(
            "ATQ" to mon.stageAtk,
            "DEF" to mon.stageDef,
            "AE" to mon.stageSpAtk,
            "DE" to mon.stageSpDef,
            "VEL" to mon.stageSpd,
            "PRE" to mon.stageAcc,
            "EVA" to mon.stageEva,
        ).filter { it.second != 0 }
        metaRow.add().expandX()
        stages.take(4).forEach { (lbl, st) ->
            val isUp = st > 0
            val col = if (isUp) {
                if (isLight) Color.valueOf("15803D") else Color.valueOf("4ADE80")
            } else {
                if (isLight) Color.valueOf("B91C1C") else Color.valueOf("F87171")
            }
            val sign = if (isUp) "+$st" else "$st"
            metaRow.add(Table().apply {
                background = UiTheme.pillDrawable(Color(col.r, col.g, col.b, 0.16f), col)
                pad(0f, 4f, 0f, 4f)
                add(Label("$lbl$sign", skin, "tiny").apply { color = col })
            }).padLeft(3f)
        }
        card.add(metaRow).expandX().fillX().padBottom(4f).row()

        // Row 3: Pixel-outlined HP bar (gradient in Cyberpunk, threshold in others)
        val maxH = maxHpOverride.coerceAtLeast(1)
        val curH = hpOverride.coerceIn(0, maxH)
        val ratio = (curH.toFloat() / maxH.toFloat()).coerceIn(0f, 1f)
        val hpBarW = if (compact) 170f else if (isPlayer) 246f else 230f

        val hpRow = Table()
        hpRow.add(Table().apply {
            background = UiTheme.roundedPanel(Color.valueOf("1E2433"), Color.valueOf("1E2433"), 3, 0)
            pad(1f, 5f, 1f, 5f)
            add(Label("PS", skin, "pixel-tiny").apply { color = Color.valueOf("FACC15") })
        }).padRight(5f)
        hpRow.add(BattleUiWidgets.hpBar(ratio, hpBarW, if (compact) 8f else 10f, useGradientHp, uiAssets))
            .expandX().left().padRight(6f)
        val hpText = if (isPlayer) "$curH/$maxH" else "${(ratio * 100).toInt()}%"
        hpRow.add(Label(hpText, skin, smallStyle).apply { color = bodyInk }).right()
        card.add(hpRow).expandX().fillX().row()

        // Row 4: EXP bar (player only)
        if (isPlayer && expMaxOverride > 0 && !compact) {
            val expRatio = (expOverride.toFloat() / expMaxOverride.toFloat()).coerceIn(0f, 1f)
            val expRow = Table().apply { padTop(3f) }
            expRow.add(Label("EXP", skin, tinyStyle).apply { color = if (isLight) Color.valueOf("1E40AF") else mutedInk }).padRight(5f)
            expRow.add(ModalChrome.statBar(expRatio, Color.valueOf("2563EB"), 290f, 4f)).expandX().left()
            card.add(expRow).expandX().fillX()
        }
        return card
    }

    private fun buildPartyTray(
        skin: Skin,
        gameState: GameState,
        uiAssets: UiAssetRegistry,
        isPlayer: Boolean,
        activeMonId: String,
        state: Pokemno.BattleState?,
        tooltips: FloatingTooltipOverlay?,
    ): Table? {
        val spec = uiAssets.themeManifest().themeById(gameState.battleUiConfig.unifiedThemeId)
        if (!isPlayer) {
            if (state == null || state.kind == Pokemno.BattleKind.BATTLE_KIND_WILD) return null
            val trayBg = uiAssets.svgNinePatch(spec.partyTrayEnemySvg, 64, 18, NinePatchInsets(8, 8, 5, 5))
                ?: skin.getDrawable("hud-pill")
            val tray = Table().apply { background = trayBg; pad(4f, 10f, 4f, 10f) }
            val rem = state.opponentRemaining.coerceIn(0, 6)
            for (i in 0 until 6) {
                val svg = if (i < rem) "ui/battle/icon_pokeball_alive.svg" else "ui/battle/icon_pokeball_empty.svg"
                uiAssets.svgTexture(svg, 24, 24)?.let { tex ->
                    tray.add(Image(tex).apply { setScaling(Scaling.fit) }).size(22f).padRight(if (i < 5) 4f else 0f)
                }
            }
            return tray
        }

        if (gameState.party.isEmpty()) return null
        val trayBg = uiAssets.svgNinePatch(spec.partyTrayPlayerSvg, 64, 18, NinePatchInsets(8, 8, 5, 5))
            ?: skin.getDrawable("hud-pill")
        val tray = Table().apply { background = trayBg; pad(4f, 10f, 4f, 10f) }
        for (i in 0 until 6) {
            val pm = gameState.party.getOrNull(i)
            val ballSvg = when {
                pm == null -> "ui/battle/icon_pokeball_empty.svg"
                pm.hp <= 0 -> "ui/battle/icon_pokeball_fainted.svg"
                pm.status.isNotBlank() && pm.status != "none" -> "ui/battle/icon_pokeball_status.svg"
                else -> "ui/battle/icon_pokeball_alive.svg"
            }
            val slot = Table().apply {
                background = if (pm?.id == activeMonId) {
                    UiTheme.roundedPanel(Color(0.32f, 0.60f, 0.51f, 0.65f), UiTheme.gold, 4, 1)
                } else {
                    skin.getDrawable("transparent")
                }
                pad(2f)
            }
            uiAssets.svgTexture(ballSvg, 28, 28)?.let { tex ->
                slot.add(Image(tex).apply { setScaling(Scaling.fit) }).size(24f)
            }
            if (pm != null && tooltips != null) {
                slot.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) {
                            val tip = FloatingTooltipOverlay.buildDarkKeybindPill(
                                skin,
                                "${pm.nickname.ifBlank { pm.name }} Nv.${pm.level}",
                                subtitle = "PS: ${pm.hp}/${pm.maxHp}" + (UiTheme.statusBadge(pm.status)?.let { " · ${it.first}" } ?: ""),
                            )
                            tooltips.showAbove(slot, tip)
                        }
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1) tooltips.hideIfAnchor(slot)
                    }
                })
            }
            tray.add(slot).size(28f).padLeft(if (i == 0) 0f else 3f)
        }
        return tray
    }

    fun rebuildSprite(skin: Skin, assets: AssetStore, holder: Group, mon: Pokemno.PokemonView, kind: String, size: Float): Image? {
        holder.clearChildren()
        holder.setSize(size, size)
        if (kind == "front") {
            val animFrames = assets.loadPokemonAnimFrontFrames(mon.speciesId, mon.isShiny, mon.formId)
            if (animFrames != null && animFrames.isNotEmpty()) {
                val img = Image(TextureRegionDrawable(animFrames[0])).apply {
                    setScaling(Scaling.fit)
                    setSize(size, size)
                    setOrigin(Align.center)
                }
                holder.addActor(img)
                return img
            }
        }
        val tex = assets.loadPokemonSprite(mon.speciesId, kind, mon.isShiny, mon.formId)
            ?: assets.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)
        return if (tex != null) {
            val img = Image(tex).apply {
                setScaling(Scaling.fit)
                setSize(size, size)
                setOrigin(Align.center)
            }
            holder.addActor(img)
            img
        } else {
            holder.addActor(Label(mon.name, skin, "pixel-medium").apply {
                setSize(size, size)
                setAlignment(Align.center)
            })
            null
        }
    }
}
