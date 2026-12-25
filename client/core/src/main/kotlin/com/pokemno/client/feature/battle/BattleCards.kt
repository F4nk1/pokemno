package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.domain.GameState
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** HUD ribbons, route/field condition chips, mini party strip, and sprite containers for BattleScreen. */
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
        val uiSkin = skin
        holder.clear()
        val (icon, text, color) = when {
            state.kind == Pokemno.BattleKind.BATTLE_KIND_TRAINER -> Triple("sword", "${state.trainerName}  ·  ${state.opponentRemaining} rest.", UiTheme.amber)
            state.kind == Pokemno.BattleKind.BATTLE_KIND_PVP -> Triple("users", state.trainerName.ifBlank { "Duelo PvP" }, UiTheme.blue)
            state.shinyClauseActive -> Triple("sparkle", "Cláusula Shiny · Captura activa", UiTheme.gold)
            state.routeLocked -> Triple("lock", "Ruta agotada · Solo Shiny", UiTheme.crimson)
            else -> Triple("unlock", "1er encuentro · Captura libre", UiTheme.accentHover)
        }
        val pill = Table().apply {
            background = uiSkin.getDrawable("hud-pill")
            pad(6f, 12f, 6f, 12f)
        }
        UiTheme.iconImage(icon, color)?.let { pill.add(it).size(15f).padRight(8f) }
        pill.add(Label(text, uiSkin, "tiny").apply { this.color = color })
        holder.add(pill).right().row()

        val fieldChips = Table().apply { padTop(6f) }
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
                pad(2f, 8f, 2f, 8f)
                add(Label(lbl, uiSkin, "tiny").apply { this.color = col })
            }).padLeft(5f)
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
                pad(2f, 8f, 2f, 8f)
                add(Label(lbl, uiSkin, "tiny").apply { this.color = col })
            }).padLeft(5f)
        }
        state.playerHazardsList.forEach { hz ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(0.22f, 0.74f, 0.97f, 0.20f))
                pad(2f, 7f, 2f, 7f)
                add(Label("Tú: $hz", uiSkin, "tiny").apply { this.color = UiTheme.blue })
            }).padLeft(5f)
        }
        state.opponentHazardsList.forEach { hz ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(0.94f, 0.27f, 0.27f, 0.20f))
                pad(2f, 7f, 2f, 7f)
                add(Label("Rival: $hz", uiSkin, "tiny").apply { this.color = UiTheme.crimson })
            }).padLeft(5f)
        }
        if (fieldChips.children.size > 0) holder.add(fieldChips).right()
    }

    fun rebuildPokemonCard(
        skin: Skin,
        gameState: GameState,
        assets: AssetStore,
        holder: Table,
        mon: Pokemno.PokemonView,
        isPlayer: Boolean,
        state: Pokemno.BattleState?,
        hpOverride: Int = mon.hp,
        maxHpOverride: Int = mon.maxHp,
        expOverride: Int = mon.exp,
        expMaxOverride: Int = mon.expToNext,
    ) {
        val uiSkin = skin
        holder.clear()
        val ribbon = Table().apply {
            background = uiSkin.getDrawable(
                when {
                    mon.isShiny -> "card-gold"
                    mon.isMega -> "card-accent"
                    else -> "hud-pill"
                },
            )
            pad(7f, 13f, 7f, 13f)
        }

        val top = Table()
        if (!isPlayer && state != null && state.kind == Pokemno.BattleKind.BATTLE_KIND_WILD && state.alreadyCaught) {
            UiTheme.iconImage("pokeball", UiTheme.crimson)?.let { top.add(it).size(13f).padRight(6f) }
        }
        val nameTxt = if (isPlayer) mon.nickname.ifBlank { mon.name } else mon.name
        top.add(Label(nameTxt, uiSkin, "outlined").apply {
            color = if (mon.isShiny) UiTheme.gold else Color.WHITE
        }).left()
        if (mon.gender == "male" || mon.gender == "female") {
            val gSym = if (mon.gender == "male") " ♂" else " ♀"
            val gCol = if (mon.gender == "male") UiTheme.blue else Color.valueOf("F472B6")
            top.add(Label(gSym, uiSkin, "outlined-small").apply { color = gCol }).left()
        }
        if (mon.isShiny) top.add(Label(" ★", uiSkin, "tiny").apply { color = UiTheme.gold }).padLeft(2f)
        if (mon.isMega) UiTheme.iconImage("mega", UiTheme.violet)?.let { top.add(it).size(13f).padLeft(5f) }
        UiTheme.statusBadge(mon.status)?.let { (code, col) ->
            top.add(Table().apply {
                background = UiTheme.pillDrawable(col)
                pad(1f, 5f, 1f, 5f)
                add(Label(code, uiSkin, "tiny").apply { color = Color.WHITE })
            }).padLeft(6f)
        }
        if (isPlayer && mon.heldItemId.isNotBlank()) {
            UiTheme.itemIcon(mon.heldItemId)?.let { tex ->
                top.add(Image(tex).apply { setScaling(Scaling.fit) }).size(16f).padLeft(6f)
            }
        }
        top.add().expandX()
        top.add(Label("Nv. ${mon.level}", uiSkin, "outlined-small")).right()
        ribbon.add(top).expandX().fillX().padBottom(4f).row()

        val maxH = maxHpOverride.coerceAtLeast(1)
        val curH = hpOverride.coerceIn(0, maxH)
        val ratio = (curH.toFloat() / maxH.toFloat()).coerceIn(0f, 1f)
        val barW = if (isPlayer) 262f else 242f

        val hpRow = Table()
        hpRow.add(Label("PS", uiSkin, "tiny").apply { color = UiTheme.gold }).padRight(6f)
        hpRow.add(ModalChrome.statBar(ratio, UiTheme.hpColor(ratio), barW, 8f)).expandX().left().padRight(8f)
        val hpText = if (isPlayer) "$curH / $maxH" else "${(ratio * 100).toInt()}%"
        hpRow.add(Label(hpText, uiSkin, "tiny").apply { color = Color.WHITE }).right()
        ribbon.add(hpRow).expandX().fillX().padBottom(3f).row()

        if (isPlayer && expMaxOverride > 0) {
            val expRatio = (expOverride.toFloat() / expMaxOverride.toFloat()).coerceIn(0f, 1f)
            val expRow = Table()
            expRow.add(Label("EXP", uiSkin, "tiny").apply { color = UiTheme.textMuted }).padRight(6f)
            expRow.add(ModalChrome.statBar(expRatio, UiTheme.blue, 295f, 3f)).expandX().left()
            ribbon.add(expRow).expandX().fillX()
        } else {
            val typesRow = Table()
            mon.typesList.forEach { t ->
                typesRow.add(Table().apply {
                    background = UiTheme.pillDrawable(UiTheme.typeColor(t))
                    pad(1f, 6f, 1f, 6f)
                    add(Label(t, uiSkin, "tiny").apply { color = Color.WHITE })
                }).padRight(4f)
            }
            typesRow.add().expandX()
            ribbon.add(typesRow).expandX().fillX()
        }

        holder.add(ribbon).expandX().fillX().row()

        if (isPlayer && gameState.party.isNotEmpty()) {
            val strip = Table().apply { padTop(4f) }
            strip.add().expandX()
            for (i in 0 until 6) {
                val pm = gameState.party.getOrNull(i)
                val slot = Table().apply {
                    background = uiSkin.getDrawable(if (pm?.id == mon.id) "hud-slot-hover" else "hud-slot")
                    pad(2f)
                }
                if (pm != null) {
                    val tex = assets.loadPokemonSprite(pm.speciesId, "icon", pm.isShiny, pm.formId)
                    if (tex != null) {
                        slot.add(Image(tex).apply {
                            setScaling(Scaling.fit)
                            if (pm.hp <= 0) color = Color(0.35f, 0.35f, 0.35f, 0.65f)
                        }).size(20f)
                    } else {
                        slot.add(Label("●", uiSkin, "tiny").apply {
                            color = if (pm.hp <= 0) UiTheme.crimson else UiTheme.accentHover
                        })
                    }
                } else {
                    slot.add(Label("·", uiSkin, "tiny").apply { color = UiTheme.textMuted })
                }
                strip.add(slot).size(24f, 24f).padLeft(3f)
            }
            holder.add(strip).expandX().fillX()
        }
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
            holder.addActor(Label(mon.name, skin, "subtitle").apply {
                setSize(size, size)
                setAlignment(Align.center)
            })
            null
        }
    }
}
