package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.ui.EffBadge
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Builds interactive battle command menus (root, moves + tooltips, unified bag, party switch, post-battle). */
internal class BattleMenus(
    skin: Skin,
    private val state: GameState,
    private val assets: AssetStore,
    private val audio: AudioManager,
    private val ws: WsProtobufClient,
    private val tooltips: FloatingTooltipOverlay,
    private val container: Table,
    private val onExitBattle: () -> Unit,
    private val onRefreshMenu: () -> Unit,
    private val onSendAction: () -> Unit,
) {
    private val uiSkin = skin
    var subMenu = "root"
    var megaSelected = false
    var actionPending = false
    var battleBagTab = "medicine"

    fun rebuild(battleState: Pokemno.BattleState, lockedByAnim: Boolean) {
        tooltips.hide()
        container.clear()
        if (lockedByAnim) {
            container.add(Label("Resolviendo turno...", uiSkin, "muted")).center()
            return
        }
        val ended = battleState.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING
        if (ended) {
            val title = when (battleState.outcome) {
                Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT -> "¡Pokémon capturado!"
                Pokemno.BattleOutcome.BATTLE_OUTCOME_WON -> "¡Victoria!"
                Pokemno.BattleOutcome.BATTLE_OUTCOME_FLED -> "Escapaste del combate"
                Pokemno.BattleOutcome.BATTLE_OUTCOME_LOST -> "Equipo debilitado"
                else -> "Fin del combate"
            }
            container.add(Label(title, uiSkin, "subtitle")).padBottom(10f).row()
            val backBtn = TextButton("Volver al mapa", uiSkin, "primary")
            backBtn.addListener(click { tooltips.hide(); onExitBattle() })
            container.add(backBtn).width(210f).height(38f)
            return
        }

        if (battleState.needsSwitch) {
            buildPartySwitchMenu(battleState, forced = true)
            return
        }

        when (subMenu) {
            "moves" -> buildMovesMenu(battleState)
            "party" -> buildPartySwitchMenu(battleState, forced = false)
            "bag", "balls" -> buildUnifiedBattleBag(battleState)
            else -> buildRootMenu(battleState)
        }
    }

    private fun buildRootMenu(battleState: Pokemno.BattleState) {
        val totalBalls = state.bag.filter { it.isBall && it.quantity > 0 }.sumOf { it.quantity }
        val totalMeds = state.bag.filter { it.usableInBattle && !it.isBall && it.quantity > 0 }.sumOf { it.quantity }
        val isPvp = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_PVP
        val isWild = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_WILD

        fun rootCmd(title: String, iconName: String, tint: Color, subtitle: String = "", disabled: Boolean = false, primary: Boolean = false, onTap: () -> Unit): Table {
            val idleBg = if (primary) "card-accent" else "battle-btn"
            val cell = Table().apply {
                background = uiSkin.getDrawable(idleBg)
                pad(8f, 14f, 8f, 14f)
                touchable = if (disabled) Touchable.disabled else Touchable.enabled
            }
            UiTheme.iconImage(iconName, if (disabled) UiTheme.textMuted else tint)?.let { cell.add(it).size(22f).padRight(10f) }
            val textCol = Table()
            textCol.add(Label(title, uiSkin, "medium").apply {
                color = if (disabled) UiTheme.textMuted else Color.WHITE
            }).left().row()
            if (subtitle.isNotBlank()) {
                textCol.add(Label(subtitle, uiSkin, "tiny").apply { color = if (disabled) UiTheme.textMuted else UiTheme.textSecondary }).left()
            }
            cell.add(textCol).expandX().left()
            if (!disabled) {
                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) cell.background = uiSkin.getDrawable("battle-btn-hover")
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = uiSkin.getDrawable(idleBg)
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        audio.playSfx("blip", 0.7f)
                        onTap()
                    }
                })
            }
            return cell
        }

        val grid = Table()
        val fightBtn = rootCmd("LUCHAR", "sword", UiTheme.iconActive, "Elegir movimiento", primary = true) {
            subMenu = "moves"
            onRefreshMenu()
        }
        val bagSub = when {
            isPvp -> "No disponible en PvP"
            isWild -> "Balls x$totalBalls · Meds x$totalMeds"
            else -> "Medicina x$totalMeds"
        }
        val bagBtn = rootCmd("MOCHILA", "bag", UiTheme.iconActive, bagSub, disabled = isPvp) {
            battleBagTab = if (isWild && totalBalls > 0 && battleState.canCatch) "balls" else "medicine"
            subMenu = "bag"
            onRefreshMenu()
        }
        val partyBtn = rootCmd("POKÉMON", "party", UiTheme.iconActive, "${state.party.count { it.hp > 0 }}/${state.party.size} activos") {
            subMenu = "party"
            onRefreshMenu()
        }
        val runBtn = rootCmd(if (isPvp) "RENDIRSE" else "HUIR", "run", if (isPvp) Color.valueOf("D98888") else UiTheme.iconIdle, if (isPvp) "Terminar duelo" else "Escapar") {
            if (actionPending) return@rootCmd
            actionPending = true
            ws.sendRun(battleState.battleId)
            onSendAction()
        }

        grid.add(fightBtn).expand().fill().pad(3f)
        grid.add(bagBtn).expand().fill().pad(3f).row()
        grid.add(partyBtn).expand().fill().pad(3f)
        grid.add(runBtn).expand().fill().pad(3f)

        if (battleState.playerMon.canMegaEvolve && !battleState.playerMon.isMega && !battleState.megaAlreadyUsed) {
            val wrap = Table()
            wrap.add(grid).expand().fill().padRight(8f)
            val megaBtn = TextButton(if (megaSelected) "MEGA\nLISTA" else "MEGA\nEVOL.", uiSkin, if (megaSelected) "warning" else "mega")
            megaBtn.addListener(click { megaSelected = !megaSelected; onRefreshMenu() })
            wrap.add(megaBtn).width(84f).expandY().fillY().pad(3f)
            container.add(wrap).expand().fill()
        } else {
            container.add(grid).expand().fill()
        }
    }

    private fun buildMoveTooltip(mv: Pokemno.MoveView, user: Pokemno.PokemonView): Table =
        FloatingTooltipOverlay.buildPaperCard(uiSkin, 265f) { inner ->
            val top = Table()
            top.add(Label(mv.name, uiSkin, "paper-bold")).expandX().left()
            val catEs = when (mv.category.lowercase()) {
                "physical" -> "Físico"
                "special" -> "Especial"
                else -> "Estado"
            }
            val catCol = when (mv.category.lowercase()) {
                "physical" -> Color.valueOf("DC2626")
                "special" -> Color.valueOf("2563EB")
                else -> Color.valueOf("475569")
            }
            top.add(Table().apply {
                background = UiTheme.pillDrawable(UiTheme.typeColor(mv.moveType))
                pad(1f, 6f, 1f, 6f)
                add(Label(mv.moveType, uiSkin, "tiny").apply { color = Color.WHITE })
            }).padRight(4f)
            top.add(Table().apply {
                background = UiTheme.pillDrawable(catCol)
                pad(1f, 6f, 1f, 6f)
                add(Label(catEs, uiSkin, "tiny").apply { color = Color.WHITE })
            })
            inner.add(top).width(252f).padBottom(5f).row()
            inner.add(FloatingTooltipOverlay.paperSeparator(uiSkin, 252f)).padBottom(5f).row()

            val statsRow = Table()
            val powTxt = if (mv.power > 0) "${mv.power}" else "—"
            val accTxt = if (mv.accuracy > 0) "${mv.accuracy}%" else "—"
            statsRow.add(Label("Potencia: $powTxt", uiSkin, "paper-bold")).padRight(14f)
            statsRow.add(Label("Precisión: $accTxt", uiSkin, "paper")).padRight(14f)
            statsRow.add(Label("PP: ${mv.pp}/${mv.maxPp}", uiSkin, "paper"))
            inner.add(statsRow).left().padBottom(4f).row()

            val hasStab = !mv.category.equals("status", true) && user.typesList.any { it.equals(mv.moveType, ignoreCase = true) }
            if (hasStab) {
                inner.add(Label("▸ Bonificación STAB (×1.5 de daño)", uiSkin, "paper-bold").apply {
                    color = Color.valueOf("15803D")
                }).left().padBottom(3f).row()
            }
            if (mv.description.isNotBlank()) {
                inner.add(FloatingTooltipOverlay.paperSeparator(uiSkin, 252f)).padBottom(4f).row()
                inner.add(Label(mv.description, uiSkin, "paper").apply { setWrap(true) }).width(252f).left()
            }
        }

    private fun buildMovesMenu(battleState: Pokemno.BattleState) {
        val header = Table()
        val back = TextButton("◂ Volver", uiSkin, "ghost")
        back.addListener(click { tooltips.hide(); subMenu = "root"; onRefreshMenu() })
        header.add(back).width(78f).height(24f).padRight(8f)
        header.add(Label("Selecciona un movimiento (pasa el cursor para detalles)", uiSkin, "tiny").apply {
            color = UiTheme.textMuted
        }).expandX().left()
        if (battleState.playerMon.canMegaEvolve && !battleState.playerMon.isMega && !battleState.megaAlreadyUsed) {
            val megaBtn = TextButton(if (megaSelected) "Mega: ON" else "Mega", uiSkin, if (megaSelected) "warning" else "mega")
            megaBtn.addListener(click { megaSelected = !megaSelected; onRefreshMenu() })
            header.add(megaBtn).width(84f).height(24f)
        }
        container.add(header).expandX().fillX().padBottom(4f).row()

        val moves = battleState.playerMon.movesList
        if (moves.none { it.pp > 0 }) {
            val struggleBtn = TextButton("Combate (Sin PP)", uiSkin, "danger").apply { isDisabled = actionPending }
            struggleBtn.addListener(click {
                if (actionPending) return@click
                tooltips.hide()
                actionPending = true
                val useMega = megaSelected
                megaSelected = false
                ws.sendBattleMove(battleState.battleId, 0, useMega)
                onSendAction()
            })
            container.add(struggleBtn).expand().fill().height(54f).pad(4f)
            return
        }

        val grid = Table()
        for (i in 0 until 4) {
            if (i < moves.size) {
                val mv = moves[i]
                val disabled = actionPending || mv.pp <= 0
                val eff = EffBadge.forMove(mv.category, mv.moveType, battleState.opponentMon.typesList)
                val cell = Table().apply {
                    background = uiSkin.getDrawable("battle-btn")
                    pad(5f, 10f, 5f, 10f)
                    touchable = Touchable.enabled
                }
                val topRow = Table()
                topRow.add(Label(mv.name, uiSkin, "small").apply {
                    color = if (disabled) UiTheme.textMuted else Color.WHITE
                }).expandX().left()
                topRow.add(Table().apply {
                    background = UiTheme.pillDrawable(UiTheme.typeColor(mv.moveType))
                    pad(1f, 6f, 1f, 6f)
                    add(Label(mv.moveType, uiSkin, "tiny").apply { color = Color.WHITE })
                }).right()
                cell.add(topRow).expandX().fillX().row()

                val botRow = Table().apply { padTop(2f) }
                botRow.add(Label(eff.label, uiSkin, "tiny").apply { color = eff.color }).expandX().left()
                botRow.add(Label("PP ${mv.pp}/${mv.maxPp}", uiSkin, "tiny").apply {
                    color = if (mv.pp <= 0) UiTheme.crimson else UiTheme.textSecondary
                }).right()
                cell.add(botRow).expandX().fillX()

                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) {
                            if (!disabled) cell.background = uiSkin.getDrawable("battle-btn-hover")
                            tooltips.showAbove(cell, buildMoveTooltip(mv, battleState.playerMon))
                        }
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = uiSkin.getDrawable("battle-btn")
                            tooltips.hideIfAnchor(cell)
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        if (disabled) return
                        tooltips.hide()
                        audio.playSfx("blip", 0.7f)
                        actionPending = true
                        val useMega = megaSelected
                        megaSelected = false
                        ws.sendBattleMove(battleState.battleId, mv.slot, useMega)
                        onSendAction()
                    }
                })
                grid.add(cell).expand().fill().height(42f).pad(2f)
            } else {
                grid.add().expand().fill().height(42f).pad(2f)
            }
            if (i % 2 == 1) grid.row()
        }
        container.add(grid).expand().fill()
    }

    private fun buildUnifiedBattleBag(battleState: Pokemno.BattleState) {
        val isWild = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_WILD
        val header = Table()
        val back = TextButton("◂ Volver", uiSkin, "ghost")
        back.addListener(click { tooltips.hide(); subMenu = "root"; onRefreshMenu() })
        header.add(back).width(78f).height(24f).padRight(8f)

        val medsBtn = TextButton("Medicina", uiSkin, if (battleBagTab == "medicine") "primary" else "ghost")
        medsBtn.addListener(click { battleBagTab = "medicine"; onRefreshMenu() })
        header.add(medsBtn).height(24f).padRight(6f)

        if (isWild) {
            val ballsBtn = TextButton(
                if (battleState.canCatch) "Poké Balls" else "Poké Balls (Bloq.)",
                uiSkin,
                if (battleBagTab == "balls") "accent" else "ghost",
            )
            ballsBtn.addListener(click { battleBagTab = "balls"; onRefreshMenu() })
            header.add(ballsBtn).height(24f).padRight(6f)
        }
        header.add().expandX()
        container.add(header).expandX().fillX().padBottom(4f).row()

        val items = if (battleBagTab == "balls" && isWild) {
            state.bag.filter { it.isBall && it.quantity > 0 }
        } else {
            state.bag.filter { it.usableInBattle && !it.isBall && it.quantity > 0 }
        }
        val grid = Table().apply { top().left() }
        if (items.isEmpty()) {
            grid.add(Label("No tienes objetos disponibles en esta pestaña.", uiSkin, "muted")).pad(12f)
        } else {
            items.forEachIndexed { idx, it ->
                val cell = Table().apply {
                    background = uiSkin.getDrawable("battle-btn")
                    pad(4f, 8f, 4f, 8f)
                    touchable = Touchable.enabled
                }
                UiTheme.itemIcon(it.itemId)?.let { tex ->
                    cell.add(Image(tex).apply { setScaling(Scaling.fit) }).size(22f).padRight(6f)
                }
                cell.add(Label(it.name, uiSkin, "tiny")).expandX().left()
                cell.add(Label("x${it.quantity}", uiSkin, "tiny").apply { color = UiTheme.gold }).right()
                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) {
                            cell.background = uiSkin.getDrawable("battle-btn-hover")
                            val tip = FloatingTooltipOverlay.buildPaperCard(uiSkin, 235f) { inner ->
                                inner.add(Label(it.name, uiSkin, "paper-bold")).row()
                                if (it.isBall && it.catchMult > 0f) {
                                    inner.add(Label("Ratio de captura: ${it.catchMult}×", uiSkin, "paper-bold")).row()
                                }
                                if (it.description.isNotBlank()) {
                                    inner.add(Label(it.description, uiSkin, "paper").apply { setWrap(true) }).width(222f)
                                }
                            }
                            tooltips.showAbove(cell, tip)
                        }
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = uiSkin.getDrawable("battle-btn")
                            tooltips.hideIfAnchor(cell)
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        if (actionPending) return
                        tooltips.hide()
                        actionPending = true
                        subMenu = "root"
                        if (it.isBall) ws.sendThrowBall(battleState.battleId, it.itemId)
                        else ws.sendBattleItem(battleState.battleId, it.itemId)
                        onSendAction()
                    }
                })
                grid.add(cell).width(240f).height(34f).padRight(6f).padBottom(4f)
                if (idx % 3 == 2) grid.row()
            }
        }
        container.add(ScrollPane(grid, uiSkin).apply { setScrollingDisabled(true, false) }).expand().fill()
    }

    private fun buildPartySwitchMenu(battleState: Pokemno.BattleState, forced: Boolean) {
        val header = Table()
        if (!forced) {
            val back = TextButton("◂ Volver", uiSkin, "ghost")
            back.addListener(click { tooltips.hide(); subMenu = "root"; onRefreshMenu() })
            header.add(back).width(78f).height(24f).padRight(8f)
        }
        val title = if (forced) "Tu Pokémon se debilitó · Elige relevo" else "Cambiar Pokémon"
        header.add(Label(title, uiSkin, "tiny").apply { if (forced) color = UiTheme.amber }).expandX().left()
        container.add(header).expandX().fillX().padBottom(4f).row()

        val grid = Table().apply { top().left() }
        state.party.forEachIndexed { idx, mon ->
            val isCurrent = mon.id == battleState.playerMon.id
            val disabled = isCurrent || mon.hp <= 0 || actionPending
            val cell = Table().apply {
                background = uiSkin.getDrawable(if (isCurrent) "slate-slot-hover" else "battle-btn")
                pad(4f, 8f, 4f, 8f)
                touchable = if (disabled) Touchable.disabled else Touchable.enabled
            }
            assets.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)?.let { tex ->
                cell.add(Image(tex).apply {
                    setScaling(Scaling.fit)
                    if (mon.hp <= 0) color = Color(0.4f, 0.4f, 0.4f, 0.65f)
                }).size(26f).padRight(6f)
            }
            val info = Table()
            val statusTxt = UiTheme.statusBadge(mon.status)?.first?.let { " [$it]" } ?: ""
            info.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}$statusTxt", uiSkin, "tiny").apply {
                color = if (mon.hp <= 0) UiTheme.textMuted else Color.WHITE
            }).left().row()
            val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
            val barRow = Table()
            barRow.add(ModalChrome.statBar(hpRatio, UiTheme.hpColor(hpRatio), 88f, 4f)).padRight(5f)
            barRow.add(Label("${mon.hp}/${mon.maxHp}", uiSkin, "tiny").apply { color = UiTheme.textMuted })
            info.add(barRow).left()
            cell.add(info).expandX().left()

            if (!disabled) {
                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) cell.background = uiSkin.getDrawable("battle-btn-hover")
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = uiSkin.getDrawable("battle-btn")
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        tooltips.hide()
                        actionPending = true
                        subMenu = "root"
                        ws.sendSwitchPokemon(battleState.battleId, mon.id)
                        onSendAction()
                    }
                })
            }
            grid.add(cell).expandX().fillX().height(38f).pad(2f)
            if (idx % 3 == 2) grid.row()
        }
        container.add(grid).expand().fill()
    }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
