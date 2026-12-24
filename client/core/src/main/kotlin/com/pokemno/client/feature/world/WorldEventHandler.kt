package com.pokemno.client.feature.world

import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameEvent
import com.pokemno.client.domain.GameState
import com.pokemno.client.net.WsProtobufClient
import pokemno.v1.Pokemno
import kotlin.math.abs

/** Drains WebSocket/domain events on the overworld screen and syncs cutscenes, HUD, and modals. */
internal class WorldEventHandler(
    private val state: GameState,
    private val maps: MapPack,
    private val audio: AudioManager,
    private val ws: WsProtobufClient,
    private val rt: WorldRuntimeState,
    private val cutscenes: WorldCutscenes,
    private val hud: WorldHud,
    private val modals: WorldModalRouter,
    private val onEnterBattleImmediately: () -> Unit,
) {
    /** Returns true if the screen transitioned away (e.g. straight into BattleScreen). */
    fun drainEvents(): Boolean {
        while (true) {
            val ev = state.pendingEvents.poll() ?: break
            when (ev) {
                is GameEvent.MoveAckReceived -> handleMoveAck(ev.ack)
                is GameEvent.StarterOptionsReceived -> modals.showStarterModal(ev.choices)
                is GameEvent.StarterChosen -> {
                    modals.closeModal()
                    hud.refreshHud()
                    hud.showToast("${ev.mon.name} se unió a tu equipo. Sal al norte hacia Ruta 101.")
                }
                is GameEvent.BattleUpdated -> {
                    if (cutscenes.isRunning()) return false
                    val st = ev.state
                    when (st.introFx) {
                        "fishing" -> cutscenes.startSequence("fishing_bite", 1.65f) { cutscenes.startBattleWipe() }
                        "trainer" -> {
                            rt.groundEffects.add(ActiveGroundFx("exclamation", st.introX.toFloat(), st.introY.toFloat(), duration = 0.72f))
                            audio.playSfx("exclamation")
                            hud.showToast("¡${st.trainerName} te vio!", 0.9f)
                            cutscenes.startSequence("trainer_spot", 0.72f) { cutscenes.startBattleWipe() }
                        }
                        "wild" -> cutscenes.startBattleWipe()
                        else -> {
                            onEnterBattleImmediately()
                            return true
                        }
                    }
                    return false
                }
                is GameEvent.DialogReceived -> handleDialog(ev)
                is GameEvent.InventoryUpdated -> {
                    hud.refreshHud()
                    if (modals.activeModalKind == "party") { modals.closeModal(); modals.togglePartyModal() }
                    else if (modals.activeModalKind == "bag") { modals.closeModal(); modals.toggleBagModal() }
                }
                is GameEvent.ShopOpened -> modals.openShopModal(ev.shop)
                is GameEvent.PcUpdated -> { hud.refreshPartyStrip(); modals.openPcModal(ev.pc) }
                is GameEvent.PokedexUpdated -> modals.openPokedexModal(ev.dex)
                is GameEvent.ProfileUpdated -> modals.openProfileModal(ev.profile)
                is GameEvent.ChatAdded -> hud.refreshChatLines()
                is GameEvent.FeedAdded -> { hud.refreshChatLines(); hud.showToast(ev.feed.message, 3.8f) }
                is GameEvent.PvpChallengeReceived -> {
                    if (state.autoDeclinePvp) {
                        ws.sendRespondPvp(ev.challenge.challengeId, false)
                        hud.showToast("Duelo PvP de ${ev.challenge.fromUsername} auto-rechazado.", 2.4f)
                    } else modals.openPvpChallengeModal(ev.challenge)
                }
                is GameEvent.MoveLearnPrompted -> modals.openMoveLearnModal(ev.prompt)
                is GameEvent.TradeInviteReceived -> {
                    if (state.autoDeclineTrade) {
                        ws.sendTradeRespond(ev.invite.tradeId, false)
                        hud.showToast("Intercambio de ${ev.invite.fromUsername} auto-rechazado.", 2.4f)
                    } else modals.openTradeInviteModal(ev.invite)
                }
                is GameEvent.TradeStateUpdated -> when (ev.trade.status) {
                    "completed" -> { modals.closeModal(); hud.showToast("¡Intercambio completado con ${ev.trade.partnerUsername}!", 4f) }
                    "cancelled" -> { modals.closeModal(); hud.showToast("Intercambio cancelado.", 3f) }
                    else -> modals.openTradeModal(ev.trade)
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
        return false
    }

    private fun handleMoveAck(ack: Pokemno.MoveAck) {
        hud.refreshHud()
        if (ack.warped) {
            audio.playSfx("door")
            audio.playMusicForMap(ack.mapId, maps, ack.musicId)
            cutscenes.warpFadeAlpha = 0.95f
            rt.groundEffects.clear()
            rt.playerStep.snapTo(ack.x, ack.y)
            rt.prevAckX = ack.x; rt.prevAckY = ack.y
            rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
            hud.showToast(state.mapName, 2.2f)
        } else if (ack.mapChanged) {
            audio.playMusicForMap(ack.mapId, maps, ack.musicId)
            val (stepDx, stepDy) = when (ack.facing) {
                Pokemno.Direction.DIRECTION_UP -> 0 to -1
                Pokemno.Direction.DIRECTION_DOWN -> 0 to 1
                Pokemno.Direction.DIRECTION_LEFT -> -1 to 0
                Pokemno.Direction.DIRECTION_RIGHT -> 1 to 0
                else -> 0 to 0
            }
            if (stepDx != 0 || stepDy != 0) {
                val startInNewX = ack.x - stepDx
                val startInNewY = ack.y - stepDy
                val shiftX = startInNewX - rt.prevAckX
                val shiftY = startInNewY - rt.prevAckY
                rt.rebaseAcrossBorder(shiftX, shiftY)
                rt.playerStep.startStep(ack.x, ack.y, ack.running, ack.surfing, ack.biking, ack.jumped)
                rt.followerX = startInNewX
                rt.followerY = startInNewY
                rt.followerFacing = ack.facing
                rt.followerStepInterp.startStep(rt.followerX, rt.followerY, ack.running, false, ack.biking, false)
                rt.followerVisible = true
                rt.followerLastPlayerX = ack.x
                rt.followerLastPlayerY = ack.y
                rt.prevAckX = ack.x
                rt.prevAckY = ack.y
                emitGroundFx(ack, startInNewX, startInNewY)
            } else {
                rt.groundEffects.clear()
                rt.playerStep.snapTo(ack.x, ack.y)
                rt.prevAckX = ack.x; rt.prevAckY = ack.y
                rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
            }
            hud.showToast(state.mapName, 2.2f)
        } else if (!ack.accepted && ack.groundFx == "bump") {
            rt.playerStep.startBump(ack.x, ack.y)
            rt.stepCooldown = MovementTimings.BUMP_SEC
            audio.playSfx("bump", 0.85f)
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
                    audio.playSfx(if (ack.surfing) "surf" else "jump")
                    rt.groundEffects.add(ActiveGroundFx("dust", ack.x.toFloat(), ack.y.toFloat(), duration = 0.36f))
                }
                emitGroundFx(ack, rt.prevAckX, rt.prevAckY)
            }
            rt.prevAckX = ack.x; rt.prevAckY = ack.y
            audio.playMusicForMap(ack.mapId, maps, ack.musicId)
        }
    }

    private fun emitGroundFx(ack: Pokemno.MoveAck, prevX: Int, prevY: Int) {
        when (ack.groundFx) {
            "tall_grass" -> { rt.groundEffects.add(ActiveGroundFx("tall_grass", ack.x.toFloat(), ack.y.toFloat(), duration = 0.38f)); audio.playSfx("grass", 0.65f) }
            "sand" -> rt.groundEffects.add(ActiveGroundFx("sand", prevX.toFloat(), prevY.toFloat(), ack.facing, duration = 1.25f))
            "bike_sand" -> rt.groundEffects.add(ActiveGroundFx("bike_sand", prevX.toFloat(), prevY.toFloat(), ack.facing, duration = 1.40f))
            "ripple" -> rt.groundEffects.add(ActiveGroundFx("ripple", ack.x.toFloat(), ack.y.toFloat(), duration = 0.45f))
        }
    }

    private fun handleDialog(ev: GameEvent.DialogReceived) {
        when (ev.fxKind) {
            "heal_center" -> {
                audio.playSfx("heal")
                if (ev.npcId.isNotBlank()) { rt.talkingNpcId = ev.npcId; rt.talkingNpcFacing = "up" }
                rt.groundEffects.add(ActiveGroundFx("heal_ball", ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 1.35f))
                hud.showToast("Curando a tus Pokémon...", 1.3f)
                cutscenes.startSequence("heal_center", 1.35f) { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            }
            "hm_cut", "hm_rock_smash", "hm_strength" -> {
                audio.playSfx("cut")
                val fxName = if (ev.fxKind == "hm_rock_smash") "rock_smash" else "cut"
                rt.groundEffects.add(ActiveGroundFx(fxName, ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 0.55f))
                cutscenes.startSequence("hm_move", 0.55f) { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            }
            "fish_fail" -> cutscenes.startSequence("fishing_miss", 1.25f) { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            "item_found" -> { audio.playSfx("caught", 0.75f); modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            else -> {
                if (ev.speaker.contains("Enfermera", ignoreCase = true) || ev.speaker.contains("Centro", ignoreCase = true)) audio.playSfx("heal")
                modals.showDialogModal(ev.speaker, ev.text, ev.npcId)
            }
        }
    }
}
