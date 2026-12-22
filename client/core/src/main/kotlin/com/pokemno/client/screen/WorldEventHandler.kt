package com.pokemno.client.screen

import com.pokemno.client.PokemnoGame
import com.pokemno.client.state.GameEvent
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.SocialModals
import com.pokemno.client.world.ActiveGroundFx
import com.pokemno.client.world.MovementTimings
import pokemno.v1.Pokemno
import kotlin.math.abs

/** Drains network/state events on the overworld screen and drives the optional 2-player demo autopilot. */
internal class WorldEventHandler(
    private val game: PokemnoGame,
    private val rt: WorldRuntimeState,
    private val hud: WorldHudController,
    private val modals: WorldModalRouter,
    private val tooltips: FloatingTooltipOverlay,
    private val onSendStep: (Pokemno.Direction) -> Unit,
) {
    private val demoQueue = ArrayDeque<Pair<Float, () -> Unit>>()
    private var demoTimer = 0f

    fun setupDemoAutopilot() {
        val role = game.autoLaunch?.demoRole ?: 0
        if (role !in 1..2 || game.demoPlayed) return
        game.demoPlayed = true
        if (role == 1) {
            demoQueue.add(0.8f to { if (game.state.selfChar?.hasStarter == false) game.ws.sendChooseStarter(0) })
            demoQueue.add(0.7f to {
                val style = Pokemno.AvatarStyle.newBuilder().setBase("brendan").setSkin(1).setHair(2).setOutfit(2).setAccent(1).setPants(1).build()
                game.state.selfAvatar = style; game.ws.sendUpdateAvatar(style)
            })
            demoQueue.add(0.6f to { onSendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.35f to { onSendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.35f to { onSendStep(Pokemno.Direction.DIRECTION_DOWN) })
            demoQueue.add(0.35f to { onSendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.6f to {
                if (game.state.chatLog.none { it.text.contains("Ruta 101") }) game.ws.sendChat("¡Hola Jugador 2! ¿Vamos a explorar Hoenn?")
            })
            demoQueue.add(0.5f to {
                hud.refreshChatLines()
                hud.showToast("Listo: WASD mover · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila", 4.5f)
            })
        } else {
            demoQueue.add(1.0f to { if (game.state.selfChar?.hasStarter == false) game.ws.sendChooseStarter(1) })
            demoQueue.add(0.7f to {
                val style = Pokemno.AvatarStyle.newBuilder().setBase("may").setSkin(1).setHair(3).setOutfit(1).setAccent(2).setPants(2).build()
                game.state.selfAvatar = style; game.ws.sendUpdateAvatar(style)
            })
            demoQueue.add(0.6f to { onSendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.35f to { onSendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.35f to { onSendStep(Pokemno.Direction.DIRECTION_DOWN) })
            demoQueue.add(0.35f to { onSendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.7f to {
                if (game.state.chatLog.none { it.text.contains("seguidores") }) game.ws.sendChat("¡Dale! Probemos seguidores, PvP e intercambio.")
            })
            demoQueue.add(0.5f to {
                hud.refreshChatLines()
                hud.showToast("Listo: WASD mover · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila", 4.5f)
            })
        }
    }

    fun updateDemo(delta: Float) {
        if (demoQueue.isNotEmpty()) {
            demoTimer += delta
            if (demoTimer >= demoQueue.first().first) {
                demoTimer = 0f
                demoQueue.removeFirst().second.invoke()
            }
        }
    }

    fun drainEvents() {
        while (true) {
            val ev = game.state.pendingEvents.poll() ?: break
            when (ev) {
                is GameEvent.MoveAckReceived -> handleMoveAck(ev.ack)
                is GameEvent.StarterOptionsReceived -> modals.showStarterModal(ev.choices)
                is GameEvent.StarterChosen -> {
                    modals.closeModal()
                    hud.refreshHud()
                    hud.showToast("${ev.mon.name} se unió a tu equipo. Sal al norte hacia Ruta 101.")
                }
                is GameEvent.BattleUpdated -> {
                    if (rt.isSequenceRunning()) return
                    val st = ev.state
                    when (st.introFx) {
                        "fishing" -> rt.startSequence("fishing_bite", 1.65f, st.introX, st.introY) { rt.startBattleWipe() }
                        "trainer" -> {
                            rt.groundEffects.add(ActiveGroundFx("exclamation", st.introX.toFloat(), st.introY.toFloat(), duration = 0.72f))
                            game.audio.playSfx("exclamation")
                            hud.showToast("¡${st.trainerName} te vio!", 0.9f)
                            rt.startSequence("trainer_spot", 0.72f, st.introX, st.introY) { rt.startBattleWipe() }
                        }
                        "wild" -> rt.startBattleWipe()
                        else -> { game.showBattleScreen(); return }
                    }
                    return
                }
                is GameEvent.DialogReceived -> handleDialog(ev)
                is GameEvent.InventoryUpdated -> {
                    hud.refreshHud()
                    if (modals.activeModalKind == "party") { modals.closeModal(); modals.togglePartyModal() }
                    else if (modals.activeModalKind == "bag") { modals.closeModal(); modals.toggleBagModal() }
                }
                is GameEvent.ShopOpened -> modals.showModal("shop", SocialModals.buildShopModal(
                    game, ev.shop,
                    onBuy = { id, qty -> game.ws.sendBuyItem(id, qty) },
                    onSell = { id, qty -> game.ws.sendSellItem(id, qty) },
                    onClose = { modals.closeModal() },
                ))
                is GameEvent.PcUpdated -> {
                    hud.refreshPartyStrip()
                    modals.showModal("pc", SocialModals.buildPcModal(
                        game, ev.pc,
                        onDeposit = { game.ws.sendDepositPokemon(it) },
                        onWithdraw = { game.ws.sendWithdrawPokemon(it) },
                        onRelease = { game.ws.sendReleasePokemon(it) },
                        onSummary = { modals.openPokemonSummary(it) },
                        tooltips = tooltips,
                        onClose = { modals.closeModal() },
                    ))
                }
                is GameEvent.PokedexUpdated -> modals.showModal("dex", SocialModals.buildPokedexModal(game, ev.dex, tooltips) { modals.closeModal() })
                is GameEvent.ProfileUpdated -> modals.showModal("profile", SocialModals.buildProfileModal(game, ev.profile) { modals.closeModal() })
                is GameEvent.ChatAdded -> hud.refreshChatLines()
                is GameEvent.FeedAdded -> { hud.refreshChatLines(); hud.showToast(ev.feed.message, 3.8f) }
                is GameEvent.PvpChallengeReceived -> {
                    if (game.state.autoDeclinePvp) {
                        game.ws.sendRespondPvp(ev.challenge.challengeId, false)
                        hud.showToast("Duelo PvP de ${ev.challenge.fromUsername} auto-rechazado.", 2.4f)
                    } else {
                        modals.showModal("pvp", SocialModals.buildPvpChallengeModal(
                            game.skin, ev.challenge,
                            onAccept = { game.ws.sendRespondPvp(ev.challenge.challengeId, true); modals.closeModal() },
                            onDecline = { game.ws.sendRespondPvp(ev.challenge.challengeId, false); modals.closeModal() },
                        ))
                    }
                }
                is GameEvent.MoveLearnPrompted -> modals.showModal("movelearn", SocialModals.buildMoveLearnModal(game, ev.prompt) { slot ->
                    game.ws.sendLearnMoveChoice(ev.prompt.pokemonId, ev.prompt.moveId, slot)
                    modals.closeModal()
                })
                is GameEvent.TradeInviteReceived -> {
                    if (game.state.autoDeclineTrade) {
                        game.ws.sendTradeRespond(ev.invite.tradeId, false)
                        hud.showToast("Intercambio de ${ev.invite.fromUsername} auto-rechazado.", 2.4f)
                    } else {
                        modals.showModal("trade_inv", SocialModals.buildTradeInviteModal(
                            game.skin, ev.invite,
                            onAccept = { game.ws.sendTradeRespond(ev.invite.tradeId, true); modals.closeModal() },
                            onDecline = { game.ws.sendTradeRespond(ev.invite.tradeId, false); modals.closeModal() },
                        ))
                    }
                }
                is GameEvent.TradeStateUpdated -> when (ev.trade.status) {
                    "completed" -> { modals.closeModal(); hud.showToast("¡Intercambio completado con ${ev.trade.partnerUsername}!", 4f) }
                    "cancelled" -> { modals.closeModal(); hud.showToast("Intercambio cancelado.", 3f) }
                    else -> modals.showModal("trade", SocialModals.buildTradeModal(
                        game, ev.trade,
                        onSelectMon = { game.ws.sendTradeSelectMon(ev.trade.tradeId, it) },
                        onConfirm = { game.ws.sendTradeConfirm(ev.trade.tradeId) },
                        onCancel = { game.ws.sendTradeCancel(ev.trade.tradeId) },
                    ))
                }
                is GameEvent.FerryPromptReceived -> modals.showFerryModal(ev.prompt)
                is GameEvent.ErrorReceived -> hud.showToast(ev.message, 4.5f)
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected) hud.showToast("Desconectado: ${ev.detail} (reconectando...)", 5f)
                    else hud.showToast("Reconectado al servidor.", 2.5f)
                }
                else -> Unit
            }
        }
    }

    private fun handleMoveAck(ack: Pokemno.MoveAck) {
        hud.refreshHud()
        if (ack.warped) {
            game.audio.playSfx("door")
            game.audio.playMusicForMap(ack.mapId, game.maps, ack.musicId)
            rt.warpFadeAlpha = 0.95f
            rt.groundEffects.clear()
            rt.playerStep.snapTo(ack.x, ack.y)
            rt.prevAckX = ack.x; rt.prevAckY = ack.y
            rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
            hud.showToast(game.state.mapName, 2.2f)
        } else if (ack.mapChanged) {
            game.audio.playMusicForMap(ack.mapId, game.maps, ack.musicId)
            rt.groundEffects.clear()
            rt.playerStep.snapTo(ack.x, ack.y)
            rt.prevAckX = ack.x; rt.prevAckY = ack.y
            rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
            hud.showToast(game.state.mapName, 2.2f)
        } else if (!ack.accepted && ack.groundFx == "bump") {
            rt.playerStep.startBump(ack.x, ack.y)
            rt.stepCooldown = MovementTimings.BUMP_SEC
            game.audio.playSfx("bump", 0.85f)
        } else if (ack.accepted) {
            val movedDist = abs(ack.x - rt.prevAckX) + abs(ack.y - rt.prevAckY)
            if (movedDist > 2) {
                rt.playerStep.snapTo(ack.x, ack.y)
                rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
            } else if (movedDist > 0) {
                rt.playerStep.startStep(ack.x, ack.y, ack.running, ack.surfing, ack.biking, ack.jumped)
                if (ack.x != rt.followerLastPlayerX || ack.y != rt.followerLastPlayerY) {
                    val stepDx = ack.x - rt.followerLastPlayerX
                    val stepDy = ack.y - rt.followerLastPlayerY
                    rt.followerX = rt.followerLastPlayerX
                    rt.followerY = rt.followerLastPlayerY
                    rt.followerFacing = when {
                        stepDx > 0 -> Pokemno.Direction.DIRECTION_RIGHT
                        stepDx < 0 -> Pokemno.Direction.DIRECTION_LEFT
                        stepDy > 0 -> Pokemno.Direction.DIRECTION_DOWN
                        stepDy < 0 -> Pokemno.Direction.DIRECTION_UP
                        else -> ack.facing
                    }
                    rt.followerStepInterp.startStep(rt.followerX, rt.followerY, ack.running, false, ack.biking, false)
                    rt.followerVisible = true
                    rt.followerLastPlayerX = ack.x; rt.followerLastPlayerY = ack.y
                }
                if (ack.jumped) {
                    game.audio.playSfx(if (ack.surfing) "surf" else "jump")
                    rt.groundEffects.add(ActiveGroundFx("dust", ack.x.toFloat(), ack.y.toFloat(), duration = 0.36f))
                }
                when (ack.groundFx) {
                    "tall_grass" -> { rt.groundEffects.add(ActiveGroundFx("tall_grass", ack.x.toFloat(), ack.y.toFloat(), duration = 0.38f)); game.audio.playSfx("grass", 0.65f) }
                    "sand" -> rt.groundEffects.add(ActiveGroundFx("sand", rt.prevAckX.toFloat(), rt.prevAckY.toFloat(), ack.facing, duration = 1.25f))
                    "bike_sand" -> rt.groundEffects.add(ActiveGroundFx("bike_sand", rt.prevAckX.toFloat(), rt.prevAckY.toFloat(), ack.facing, duration = 1.40f))
                    "ripple" -> rt.groundEffects.add(ActiveGroundFx("ripple", ack.x.toFloat(), ack.y.toFloat(), duration = 0.45f))
                }
            }
            rt.prevAckX = ack.x; rt.prevAckY = ack.y
            game.audio.playMusicForMap(ack.mapId, game.maps, ack.musicId)
        }
    }

    private fun handleDialog(ev: GameEvent.DialogReceived) {
        when (ev.fxKind) {
            "heal_center" -> {
                game.audio.playSfx("heal")
                if (ev.npcId.isNotBlank()) { rt.talkingNpcId = ev.npcId; rt.talkingNpcFacing = "up" }
                rt.groundEffects.add(ActiveGroundFx("heal_ball", ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 1.35f))
                hud.showToast("Curando a tus Pokémon...", 1.3f)
                rt.startSequence("heal_center", 1.35f, ev.fxX, ev.fxY) { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            }
            "hm_cut", "hm_rock_smash", "hm_strength" -> {
                game.audio.playSfx("cut")
                val fxName = if (ev.fxKind == "hm_rock_smash") "rock_smash" else "cut"
                rt.groundEffects.add(ActiveGroundFx(fxName, ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 0.55f))
                rt.startSequence("hm_move", 0.55f, ev.fxX, ev.fxY) { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            }
            "fish_fail" -> rt.startSequence("fishing_miss", 1.25f, ev.fxX, ev.fxY) { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            "item_found" -> { game.audio.playSfx("caught", 0.75f); modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            else -> {
                if (ev.speaker.contains("Enfermera", ignoreCase = true) || ev.speaker.contains("Centro", ignoreCase = true)) game.audio.playSfx("heal")
                modals.showDialogModal(ev.speaker, ev.text, ev.npcId)
            }
        }
    }
}
