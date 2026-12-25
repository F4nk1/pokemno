package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.ui.EffBadge
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.NinePatchInsets
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import kotlin.math.roundToInt

/**
 * R08, R09, R11: Pixel SVG command deck with crisp zero-rebuild hover feedback (bg swap, 2px lift,
 * focus chevron, subtle hover tick SFX), canonical 2:1 PBH Type Badges on Move Cards & Tooltips,
 * and theme-matched pixel `X` back buttons.
 */
internal class BattleMenus(
    skin: Skin,
    private val state: GameState,
    private val uiAssets: UiAssetRegistry,
    private val audio: AudioManager,
    private val ws: WsProtobufClient,
    private val tooltips: FloatingTooltipOverlay,
    private val container: Table,
    private val onExitBattle: () -> Unit,
    private val onRefreshMenu: () -> Unit,
    private val onSendAction: () -> Unit,
    private val onOpenBagOverlay: () -> Unit,
    private val onOpenPartyOverlay: (forced: Boolean) -> Unit,
) {
    private val uiSkin = skin
    var subMenu = "root" // "root" | "moves"
    var megaSelected = false
    var actionPending = false
    var focusIndex = 0

    fun rebuild(battleState: Pokemno.BattleState, lockedByAnim: Boolean) {
        tooltips.hide()
        container.clear()
        val themeSpec = uiAssets.themeManifest().themeById(state.battleUiConfig.unifiedThemeId)
        val isLight = themeSpec.isLightHud
        if (lockedByAnim) {
            container.add(Label("Resolviendo turno...", uiSkin, if (isLight) "pixel-dark" else "pixel-medium").apply {
                color = if (isLight) Color.valueOf(themeSpec.mutedTextHex) else UiTheme.textSecondary
            }).center()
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
            container.add(Label(title, uiSkin, if (themeSpec.id == "cyberpunk") "pixel-holo-header" else "pixel-title").apply {
                if (themeSpec.id != "cyberpunk") color = UiTheme.gold
            }).padBottom(8f).row()
            val backBtn = TextButton("Volver al mapa [Enter]", uiSkin, "primary")
            backBtn.addListener(click { tooltips.hide(); onExitBattle() })
            container.add(backBtn).width(240f).height(38f)
            return
        }

        if (battleState.needsSwitch) {
            container.add(Label("Elige un Pokémon de relevo...", uiSkin, if (isLight) "pixel-dark" else "pixel-medium").apply {
                color = if (isLight) Color.valueOf("B45309") else UiTheme.amber
            }).center()
            return
        }

        when (subMenu) {
            "moves" -> buildMovesMenu(battleState)
            else -> buildRootMenu(battleState)
        }
    }

    fun activateSlot(slotIdx: Int, battleState: Pokemno.BattleState) {
        if (actionPending) return
        val ended = battleState.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING
        if (ended) {
            if (slotIdx == 0) onExitBattle()
            return
        }
        if (subMenu == "root") {
            val isPvp = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_PVP
            val isTrainer = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_TRAINER
            when (slotIdx) {
                0 -> { audio.playSfx("blip", 0.7f); subMenu = "moves"; focusIndex = 0; onRefreshMenu() }
                1 -> if (!isPvp) { audio.playSfx("blip", 0.7f); onOpenBagOverlay() }
                2 -> { audio.playSfx("blip", 0.7f); onOpenPartyOverlay(false) }
                3 -> if (!isTrainer || isPvp) {
                    audio.playSfx("blip", 0.7f)
                    actionPending = true
                    ws.sendRun(battleState.battleId)
                    onSendAction()
                }
            }
        } else if (subMenu == "moves") {
            val moves = battleState.playerMon.movesList
            if (moves.none { it.pp > 0 }) {
                actionPending = true
                val useMega = megaSelected
                megaSelected = false
                ws.sendBattleMove(battleState.battleId, 0, useMega)
                onSendAction()
                return
            }
            val mv = moves.getOrNull(slotIdx) ?: return
            if (mv.pp <= 0) return
            tooltips.hide()
            audio.playSfx("click", 0.75f)
            actionPending = true
            val useMega = megaSelected
            megaSelected = false
            ws.sendBattleMove(battleState.battleId, mv.slot, useMega)
            onSendAction()
        }
    }

    private fun buildRootMenu(battleState: Pokemno.BattleState) {
        val totalBalls = state.bag.filter { it.isBall && it.quantity > 0 }.sumOf { it.quantity }
        val totalMeds = state.bag.filter { it.usableInBattle && !it.isBall && it.quantity > 0 }.sumOf { it.quantity }
        val isPvp = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_PVP
        val isTrainer = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_TRAINER
        val isWild = battleState.kind == Pokemno.BattleKind.BATTLE_KIND_WILD
        val kb = state.battleKeybinds

        fun cmdButton(
            idx: Int,
            title: String,
            subtitle: String,
            idleSvg: String,
            hoverSvg: String,
            keyAction: BattleInputAction,
            disabled: Boolean = false,
            disabledTooltip: String = "",
            onTap: () -> Unit,
        ): Table {
            val idleBg = uiAssets.svgNinePatch(idleSvg, 64, 24, NinePatchInsets(22, 6, 4, 4))
                ?: uiSkin.getDrawable("battle-btn")
            val hoverBg = uiAssets.svgNinePatch(hoverSvg, 64, 24, NinePatchInsets(22, 6, 4, 4))
                ?: uiSkin.getDrawable("battle-btn-hover")

            val chevron = Label("▸", uiSkin, "pixel-outlined").apply { color = Color.valueOf("FEF08A") }
            val cell = Table().apply {
                background = idleBg
                pad(6f, 34f, 6f, 10f)
                if (disabled) color.a = 0.48f
            }
            val textCol = Table()
            val titleRow = Table()
            titleRow.add(chevron).width(12f).padRight(2f)
            titleRow.add(Label(title, uiSkin, "pixel-outlined")).left()
            textCol.add(titleRow).left().row()
            if (subtitle.isNotBlank()) {
                textCol.add(Label(subtitle, uiSkin, "tiny").apply { color = Color(1f, 0.98f, 0.92f, 0.90f) }).left()
            }
            cell.add(textCol).expandX().left()

            cell.add(Table().apply {
                background = UiTheme.roundedPanel(Color(0f, 0f, 0f, 0.42f), Color(1f, 1f, 1f, 0.65f), 3, 1)
                pad(1f, 5f, 1f, 5f)
                add(Label(kb.shortKeycap(keyAction), uiSkin, "pixel-tiny").apply { color = Color.WHITE })
            }).right().top()

            return BattleUiWidgets.attachHoverFx(
                card = cell,
                audio = audio,
                idleBg = idleBg,
                hoverBg = hoverBg,
                disabled = disabled,
                initiallyFocused = focusIndex == idx && !disabled,
                chevron = chevron,
                onEnter = {
                    if (disabled && disabledTooltip.isNotBlank()) {
                        tooltips.showAbove(cell, FloatingTooltipOverlay.buildDarkKeybindPill(uiSkin, disabledTooltip))
                    } else if (!disabled) {
                        focusIndex = idx
                    }
                },
                onExit = {
                    if (disabledTooltip.isNotBlank()) tooltips.hideIfAnchor(cell)
                },
                onClick = {
                    tooltips.hide()
                    audio.playSfx("blip", 0.72f)
                    onTap()
                },
            )
        }

        val grid = Table()
        val bagSub = when {
            isPvp -> "Bloq. en PvP"
            isWild -> "Balls ×$totalBalls · Obj ×$totalMeds"
            else -> "Objetos ×$totalMeds"
        }
        grid.add(
            cmdButton(0, "LUCHAR", "4 movimientos", "ui/battle/battle_cmd_fight.svg", "ui/battle/battle_cmd_fight_hover.svg", BattleInputAction.SLOT_1) {
                subMenu = "moves"; focusIndex = 0; onRefreshMenu()
            },
        ).expand().fill().pad(3f)
        grid.add(
            cmdButton(1, "MOCHILA", bagSub, "ui/battle/battle_cmd_bag.svg", "ui/battle/battle_cmd_bag_hover.svg", BattleInputAction.SLOT_2, disabled = isPvp, disabledTooltip = "No disponible en duelos PvP") {
                onOpenBagOverlay()
            },
        ).expand().fill().pad(3f).row()
        grid.add(
            cmdButton(2, "POKÉMON", "${state.party.count { it.hp > 0 }}/${state.party.size} listos", "ui/battle/battle_cmd_pokemon.svg", "ui/battle/battle_cmd_pokemon_hover.svg", BattleInputAction.SLOT_3) {
                onOpenPartyOverlay(false)
            },
        ).expand().fill().pad(3f)
        grid.add(
            cmdButton(
                3,
                if (isPvp) "RENDIRSE" else "HUIR",
                if (isPvp) "Terminar duelo" else if (isTrainer) "Duelo entrenador" else "Escapar",
                "ui/battle/battle_cmd_run.svg",
                "ui/battle/battle_cmd_run_hover.svg",
                BattleInputAction.SLOT_4,
                disabled = isTrainer && !isPvp,
                disabledTooltip = "No puedes huir de un entrenador",
            ) {
                if (actionPending) return@cmdButton
                actionPending = true
                ws.sendRun(battleState.battleId)
                onSendAction()
            },
        ).expand().fill().pad(3f)

        if (battleState.playerMon.canMegaEvolve && !battleState.playerMon.isMega && !battleState.megaAlreadyUsed) {
            val wrap = Table()
            wrap.add(grid).expand().fill().padRight(6f)
            val megaBtn = TextButton(if (megaSelected) "MEGA\nON [${kb.shortKeycap(BattleInputAction.MEGA)}]" else "MEGA\n[${kb.shortKeycap(BattleInputAction.MEGA)}]", uiSkin, if (megaSelected) "warning" else "mega")
            megaBtn.addListener(click { megaSelected = !megaSelected; onRefreshMenu() })
            wrap.add(megaBtn).width(80f).expandY().fillY().pad(3f)
            container.add(wrap).expand().fill()
        } else {
            container.add(grid).expand().fill()
        }
    }

    private fun buildMoveTooltip(mv: Pokemno.MoveView, user: Pokemno.PokemonView): Table =
        FloatingTooltipOverlay.buildPaperCard(uiSkin, 292f) { inner ->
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
            // Canonical 2:1 PBH Type Badge inside tooltip!
            top.add(BattleUiWidgets.typeBadge(uiSkin, mv.moveType, compact = false)).padRight(4f)
            top.add(Table().apply {
                background = UiTheme.pillDrawable(catCol)
                pad(1f, 6f, 1f, 6f)
                add(Label(catEs, uiSkin, "tiny").apply { color = Color.WHITE })
            })
            inner.add(top).width(280f).padBottom(5f).row()
            inner.add(FloatingTooltipOverlay.paperSeparator(uiSkin, 280f)).padBottom(5f).row()

            val statsRow = Table()
            val powTxt = if (mv.power > 0) "${mv.power}" else "—"
            val accTxt = if (mv.accuracy > 0) "${mv.accuracy}%" else "—"
            statsRow.add(Label("Pot.: $powTxt", uiSkin, "paper-bold")).padRight(12f)
            statsRow.add(Label("Prec.: $accTxt", uiSkin, "paper")).padRight(12f)
            statsRow.add(Label("PP: ${mv.pp}/${mv.maxPp}", uiSkin, "paper"))
            inner.add(statsRow).left().padBottom(3f).row()

            if (!mv.category.equals("status", true)) {
                val isSpec = mv.category.equals("special", true)
                val baseStat = if (isSpec) user.statSpAtk else user.statAtk
                val stage = if (isSpec) user.stageSpAtk else user.stageAtk
                if (baseStat > 0) {
                    val mult = if (stage >= 0) (2 + stage) / 2f else 2f / (2 - stage)
                    val effStat = (baseStat * mult).roundToInt()
                    val statName = if (isSpec) "At. Esp." else "Ataque"
                    val stageTxt = if (stage != 0) " (×${"%.2f".format(mult)}, etapa ${if (stage > 0) "+$stage" else stage})" else ""
                    inner.add(Label("$statName actual: $effStat$stageTxt", uiSkin, "paper").apply {
                        color = Color.valueOf("1E3A8A")
                    }).left().padBottom(3f).row()
                }
            }

            val hasStab = !mv.category.equals("status", true) && user.typesList.any { it.equals(mv.moveType, ignoreCase = true) }
            if (hasStab) {
                inner.add(Label("▸ Bonificación STAB (×1.5 daño)", uiSkin, "paper-bold").apply {
                    color = Color.valueOf("15803D")
                }).left().padBottom(3f).row()
            }
            if (mv.description.isNotBlank()) {
                inner.add(FloatingTooltipOverlay.paperSeparator(uiSkin, 280f)).padBottom(4f).row()
                inner.add(Label(mv.description, uiSkin, "paper").apply { setWrap(true) }).width(280f).left()
            }
        }

    private fun buildMovesMenu(battleState: Pokemno.BattleState) {
        val kb = state.battleKeybinds
        val themeSpec = uiAssets.themeManifest().themeById(state.battleUiConfig.unifiedThemeId)
        val header = Table()
        header.add(
            BattleTargetPicker.buildBackButton(uiAssets, audio, themeSpec) {
                tooltips.hide()
                subMenu = "root"
                focusIndex = 0
                onRefreshMenu()
            },
        ).size(38f, 28f).padRight(8f)
        header.add(Label("MOVIMIENTOS · [${kb.shortKeycap(BattleInputAction.BACK)}] Volver", uiSkin, if (themeSpec.isLightHud) "pixel-dark-tiny" else "pixel-tiny").apply {
            color = if (themeSpec.isLightHud) Color.valueOf(themeSpec.mutedTextHex) else UiTheme.textSecondary
        }).expandX().left()
        if (battleState.playerMon.canMegaEvolve && !battleState.playerMon.isMega && !battleState.megaAlreadyUsed) {
            val megaBtn = TextButton(if (megaSelected) "MEGA: ON [${kb.shortKeycap(BattleInputAction.MEGA)}]" else "MEGA [${kb.shortKeycap(BattleInputAction.MEGA)}]", uiSkin, if (megaSelected) "warning" else "mega")
            megaBtn.addListener(click { megaSelected = !megaSelected; onRefreshMenu() })
            header.add(megaBtn).width(106f).height(26f)
        }
        container.add(header).expandX().fillX().padBottom(3f).row()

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
                val (pHex, lHex, dHex) = UiTheme.typePalette(mv.moveType)
                val tokens = mapOf("TYPE_PRIMARY" to pHex, "TYPE_LIGHT" to lHex, "TYPE_DARK" to dHex)
                val idleBg = uiAssets.svgNinePatch("ui/battle/battle_btn_attack.svg", 64, 24, NinePatchInsets(10, 6, 4, 4), tokens)
                    ?: uiSkin.getDrawable("battle-btn")
                val hoverBg = uiAssets.svgNinePatch("ui/battle/battle_btn_attack_hover.svg", 64, 24, NinePatchInsets(10, 6, 4, 4), tokens)
                    ?: uiSkin.getDrawable("battle-btn-hover")

                val chevron = Label("▸", uiSkin, "pixel-dark-small").apply { color = Color.valueOf("B45309") }
                val cell = Table().apply {
                    background = idleBg
                    pad(3f, 10f, 3f, 8f)
                    if (disabled) color.a = 0.55f
                }

                // Top row: (1) Full Spanish Name + (2) Category icon + (3) Canonical 2:1 Type Badge
                val topRow = Table()
                val shortName = if (mv.name.length > 18) mv.name.take(17) + "…" else mv.name
                topRow.add(chevron).width(10f).padRight(2f)
                topRow.add(Label("[${i + 1}] $shortName", uiSkin, "pixel-dark-small").apply {
                    color = if (disabled) Color.valueOf("6B7280") else Color.valueOf("1F2421")
                }).expandX().left()
                uiAssets.categoryIcon(mv.category)?.let { catTex ->
                    topRow.add(Image(catTex).apply { setScaling(Scaling.fit) }).size(16f).padRight(4f)
                }
                topRow.add(BattleUiWidgets.typeBadge(uiSkin, mv.moveType, compact = true)).right()
                cell.add(topRow).expandX().fillX().row()

                // Bottom row: (4) Base Power + (5) Effectiveness + (6) PP
                val botRow = Table().apply { padTop(1f) }
                val powTxt = if (mv.power > 0) "Pot.${mv.power}" else "Estado"
                botRow.add(Label(powTxt, uiSkin, "pixel-dark-tiny")).padRight(8f)
                val effDarkColor = when {
                    eff.label.contains("4") || eff.label.contains("Muy") -> Color.valueOf("15803D")
                    eff.label.contains("Poco") -> Color.valueOf("C2410C")
                    eff.label.contains("Inmune") -> Color.valueOf("991B1B")
                    eff.label.contains("Estado") -> Color.valueOf("1D4ED8")
                    else -> Color.valueOf("4B5563")
                }
                botRow.add(Label(eff.label, uiSkin, "pixel-dark-tiny").apply { color = effDarkColor }).expandX().left()
                val ppRatio = if (mv.maxPp > 0) mv.pp.toFloat() / mv.maxPp else 0f
                val ppCol = when {
                    mv.pp <= 0 -> Color.valueOf("B91C1C")
                    ppRatio <= 0.30f -> Color.valueOf("B45309")
                    else -> Color.valueOf("1F2421")
                }
                botRow.add(Label("PP ${mv.pp}/${mv.maxPp}", uiSkin, "pixel-dark-tiny").apply { color = ppCol }).right()
                cell.add(botRow).expandX().fillX()

                val wrapped = BattleUiWidgets.attachHoverFx(
                    card = cell,
                    audio = audio,
                    idleBg = idleBg,
                    hoverBg = hoverBg,
                    disabled = disabled,
                    initiallyFocused = focusIndex == i && !disabled,
                    chevron = chevron,
                    onEnter = {
                        focusIndex = i
                        tooltips.showAbove(cell, buildMoveTooltip(mv, battleState.playerMon))
                    },
                    onExit = { toActor ->
                        if (toActor == null || !toActor.isDescendantOf(cell)) tooltips.hideIfAnchor(cell)
                    },
                    onClick = {
                        tooltips.hide()
                        audio.playSfx("click", 0.75f)
                        actionPending = true
                        val useMega = megaSelected
                        megaSelected = false
                        ws.sendBattleMove(battleState.battleId, mv.slot, useMega)
                        onSendAction()
                    },
                )
                grid.add(wrapped).expand().fill().height(42f).pad(2f)
            } else {
                grid.add().expand().fill().height(42f).pad(2f)
            }
            if (i % 2 == 1) grid.row()
        }
        container.add(grid).expand().fill()
    }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
