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
                        "fishing" -> cutscenes.startSequence("fishing_bite", 1.65f) { cutscenes.startBattleWipe("fishing") }
                        "trainer" -> {
                            rt.groundEffects.add(ActiveGroundFx("exclamation", st.introX.toFloat(), st.introY.toFloat(), duration = 0.65f))
                            audio.playSfx("exclamation")
                            hud.showToast("¡${st.trainerName} te vio!", 1.1f)
                            val self = state.selfChar
                            val meta = maps.metas[state.mapId]
                            val nowMs = System.currentTimeMillis()
                            val trainerNpc = meta?.npcs?.firstOrNull { n ->
                                if (n.action != "trainer") return@firstOrNull false
                                val pose = NpcMotion.evaluate(n, nowMs, self?.facing ?: Pokemno.Direction.DIRECTION_DOWN, false, "")
                                kotlin.math.round(pose.renderX).toInt() == st.introX && kotlin.math.round(pose.renderY).toInt() == st.introY
                            }
                            if (self != null && trainerNpc != null) {
                                cutscenes.startTrainerApproachSequence(
                                    npcId = trainerNpc.id,
                                    sprite = trainerNpc.sprite,
                                    trainerX = st.introX,
                                    trainerY = st.introY,
                                    playerX = self.x,
                                    playerY = self.y,
                                ) { cutscenes.startBattleWipe("trainer", st.trainerName) }
                            } else {
                                cutscenes.startSequence("trainer_spot", 0.72f) { cutscenes.startBattleWipe("trainer", st.trainerName) }
                            }
                        }
                        "wild" -> cutscenes.startBattleWipe(if (state.surfing) "water" else "wild")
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
                is GameEvent.PcUpdated -> {
                    hud.refreshPartyStrip()
                    state.selfChar?.let { self ->
                        val (dx, dy) = when (self.facing) {
                            Pokemno.Direction.DIRECTION_UP -> 0 to -1
                            Pokemno.Direction.DIRECTION_DOWN -> 0 to 1
                            Pokemno.Direction.DIRECTION_LEFT -> -1 to 0
                            Pokemno.Direction.DIRECTION_RIGHT -> 1 to 0
                            else -> 0 to -1
                        }
                        rt.groundEffects.add(ActiveGroundFx("pc_turn_on", (self.x + dx).toFloat(), (self.y + dy).toFloat(), duration = 0.75f))
                        audio.playSfx("blip", 0.85f)
                    }
                    modals.openPcModal(ev.pc)
                }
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
        val wasDoorEnter = rt.doorEnterInFlight
        rt.doorEnterInFlight = false
        rt.playerHiddenInDoor = false
        if (ack.warped) {
            audio.playMusicForMap(ack.mapId, maps, ack.musicId)
            cutscenes.warpFadeAlpha = 0.95f
            rt.groundEffects.clear()
            rt.prevAckX = ack.x; rt.prevAckY = ack.y
            val mapDoors = maps.metas[ack.mapId]?.doors
            val exitDoor = if (ack.facing == Pokemno.Direction.DIRECTION_DOWN) {
                mapDoors?.firstOrNull { it.x == ack.x && it.y == ack.y - 1 }
                    ?: mapDoors?.firstOrNull { it.x == ack.x && it.y == ack.y }
            } else {
                mapDoors?.firstOrNull { it.x == ack.x && it.y == ack.y }
            }
            if (rt.flyLandingPending) {
                rt.activeDoor = null
                rt.playerStep.snapTo(ack.x, ack.y)
                cutscenes.startFlyLandSequence(ack.x, ack.y)
            } else if (exitDoor != null) {
                cutscenes.startDoorExitSequence(exitDoor, ack.x, ack.y)
            } else {
                rt.activeDoor = null
                rt.playerStep.snapTo(ack.x, ack.y)
                rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
                if (!wasDoorEnter) audio.playSfx("door")
            }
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
                val prevFollowerX = rt.followerX
                val prevFollowerY = rt.followerY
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
                if (state.showFollower && !ack.surfing && state.party.isNotEmpty()) {
                    emitFollowerTerrainFx(ack.mapId, rt.followerX, rt.followerY, prevFollowerX, prevFollowerY, rt.followerFacing)
                }
            } else {
                rt.groundEffects.clear()
                rt.playerStep.snapTo(ack.x, ack.y)
                rt.prevAckX = ack.x; rt.prevAckY = ack.y
                rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
            }
            hud.showToast(state.mapName, 2.2f)
        } else if (!ack.accepted) {
            if (wasDoorEnter || rt.activeDoor != null) {
                rt.activeDoor = null
                rt.playerStep.snapTo(ack.x, ack.y)
                cutscenes.warpFadeAlpha = 0f
            }
            if (ack.groundFx == "bump") {
                rt.playerStep.startBump(ack.x, ack.y)
                rt.stepCooldown = MovementTimings.BUMP_SEC
                audio.playSfx("bump", 0.85f)
            }
        } else if (ack.accepted) {
            val movedDist = abs(ack.x - rt.prevAckX) + abs(ack.y - rt.prevAckY)
            if (movedDist > 2) {
                rt.playerStep.snapTo(ack.x, ack.y)
                rt.snapFollowerBehind(ack.x, ack.y, ack.facing)
            } else if (movedDist > 0) {
                rt.playerStep.startStep(ack.x, ack.y, ack.running, ack.surfing, ack.biking, ack.jumped)
                if (ack.x != rt.followerLastPlayerX || ack.y != rt.followerLastPlayerY) {
                    val prevFollowerX = rt.followerX
                    val prevFollowerY = rt.followerY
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
                    if (state.showFollower && !ack.surfing && state.party.isNotEmpty()) {
                        emitFollowerTerrainFx(ack.mapId, rt.followerX, rt.followerY, prevFollowerX, prevFollowerY, rt.followerFacing)
                    }
                }
                if (ack.jumped) {
                    audio.playSfx(if (ack.surfing) "surf" else "jump")
                    when {
                        ack.surfing || ack.groundFx == "splash" || ack.groundFx == "ripple" ->
                            rt.groundEffects.add(ActiveGroundFx("jump_big_splash", ack.x.toFloat(), ack.y.toFloat(), duration = 0.44f))
                        ack.groundFx == "long_grass" ->
                            rt.groundEffects.add(ActiveGroundFx("jump_long_grass", ack.x.toFloat(), ack.y.toFloat(), duration = 0.48f))
                        ack.groundFx == "tall_grass" ->
                            rt.groundEffects.add(ActiveGroundFx("jump_tall_grass", ack.x.toFloat(), ack.y.toFloat(), duration = 0.42f))
                        else ->
                            rt.groundEffects.add(ActiveGroundFx("dust", ack.x.toFloat(), ack.y.toFloat(), duration = 0.36f))
                    }
                }
                emitGroundFx(ack, rt.prevAckX, rt.prevAckY)
            }
            rt.prevAckX = ack.x; rt.prevAckY = ack.y
            audio.playMusicForMap(ack.mapId, maps, ack.musicId)
        }
    }

    private fun emitGroundFx(ack: Pokemno.MoveAck, prevX: Int, prevY: Int) {
        when (ack.groundFx) {
            "tall_grass" -> {
                rt.groundEffects.add(ActiveGroundFx("tall_grass", ack.x.toFloat(), ack.y.toFloat(), duration = 0.42f))
                audio.playSfx("grass", 0.65f)
            }
            "long_grass" -> {
                rt.groundEffects.add(ActiveGroundFx("long_grass", ack.x.toFloat(), ack.y.toFloat(), duration = 0.46f))
                audio.playSfx("grass", 0.72f)
            }
            "ash" -> {
                rt.groundEffects.add(ActiveGroundFx("ash", ack.x.toFloat(), ack.y.toFloat(), duration = 0.48f))
                rt.groundEffects.add(ActiveGroundFx("ash_puff", ack.x.toFloat(), ack.y.toFloat(), duration = 0.46f))
                audio.playSfx("grass", 0.55f)
            }
            "sand" -> rt.groundEffects.add(ActiveGroundFx("sand", prevX.toFloat(), prevY.toFloat(), ack.facing, duration = 1.25f))
            "deep_sand" -> {
                rt.groundEffects.add(ActiveGroundFx("deep_sand", prevX.toFloat(), prevY.toFloat(), ack.facing, duration = 1.35f))
                rt.groundEffects.add(ActiveGroundFx("sand_pile", ack.x.toFloat(), ack.y.toFloat(), duration = 0.38f))
            }
            "bike_sand" -> rt.groundEffects.add(ActiveGroundFx("bike_sand", prevX.toFloat(), prevY.toFloat(), ack.facing, duration = 1.40f))
            "splash" -> {
                rt.groundEffects.add(ActiveGroundFx("splash", ack.x.toFloat(), ack.y.toFloat(), duration = 0.34f))
                rt.groundEffects.add(ActiveGroundFx("jump_small_splash", ack.x.toFloat(), ack.y.toFloat(), duration = 0.36f))
                audio.playSfx("surf", 0.38f)
            }
            "hot_springs" -> rt.groundEffects.add(ActiveGroundFx("hot_springs", ack.x.toFloat(), ack.y.toFloat(), duration = 0.52f))
            "ripple" -> rt.groundEffects.add(ActiveGroundFx("ripple", ack.x.toFloat(), ack.y.toFloat(), duration = 0.45f))
        }
    }

    private fun emitFollowerTerrainFx(
        mapId: String,
        fx: Int,
        fy: Int,
        prevFx: Int,
        prevFy: Int,
        facing: Pokemno.Direction,
    ) {
        val kind = maps.metas[mapId]?.groundFxAt(fx, fy).orEmpty()
        when (kind) {
            "tall_grass" -> rt.groundEffects.add(ActiveGroundFx("tall_grass", fx.toFloat(), fy.toFloat(), duration = 0.38f))
            "long_grass" -> rt.groundEffects.add(ActiveGroundFx("long_grass", fx.toFloat(), fy.toFloat(), duration = 0.42f))
            "ash" -> rt.groundEffects.add(ActiveGroundFx("ash_puff", fx.toFloat(), fy.toFloat(), duration = 0.44f))
            "sand" -> rt.groundEffects.add(ActiveGroundFx("sand", prevFx.toFloat(), prevFy.toFloat(), facing, duration = 1.10f))
            "deep_sand" -> rt.groundEffects.add(ActiveGroundFx("deep_sand", prevFx.toFloat(), prevFy.toFloat(), facing, duration = 1.20f))
            "splash" -> rt.groundEffects.add(ActiveGroundFx("splash", fx.toFloat(), fy.toFloat(), duration = 0.30f))
            "hot_springs" -> rt.groundEffects.add(ActiveGroundFx("hot_springs", fx.toFloat(), fy.toFloat(), duration = 0.48f))
        }
    }

    private fun handleDialog(ev: GameEvent.DialogReceived) {
        when (ev.fxKind) {
            "heal_center" -> {
                hud.showToast("Curando a tus Pokémon...", 1.8f)
                cutscenes.startHealCenterSequence(ev.npcId, ev.fxX, ev.fxY, state.party.size) {
                    modals.showDialogModal(ev.speaker, ev.text, ev.npcId)
                }
            }
            "hm_cut", "hm_rock_smash", "hm_strength" -> {
                val moveName = when (ev.fxKind) {
                    "hm_cut" -> "Corte"
                    "hm_rock_smash" -> "Golpe Roca"
                    else -> "Fuerza"
                }
                cutscenes.showFieldMoveBanner(moveName)
                audio.playSfx(if (ev.fxKind == "hm_strength") "bump" else "cut")
                val obsKind = ev.fxKind.removePrefix("hm_")
                val self = state.selfChar
                val (pushDx, pushDy) = if (obsKind == "strength" && self != null) {
                    when (self.facing) {
                        Pokemno.Direction.DIRECTION_UP -> 0 to -1
                        Pokemno.Direction.DIRECTION_DOWN -> 0 to 1
                        Pokemno.Direction.DIRECTION_LEFT -> -1 to 0
                        Pokemno.Direction.DIRECTION_RIGHT -> 1 to 0
                        else -> 0 to 1
                    }
                } else 0 to 0
                rt.activeObstacle = ActiveObstacleAnim(
                    kind = obsKind,
                    startX = ev.fxX.toFloat(),
                    startY = ev.fxY.toFloat(),
                    endX = (ev.fxX + pushDx).toFloat(),
                    endY = (ev.fxY + pushDy).toFloat(),
                    duration = if (obsKind == "strength") 0.65f else 0.58f,
                )
                if (obsKind == "strength") {
                    rt.groundEffects.add(ActiveGroundFx("dust", ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 0.45f))
                } else {
                    val fxName = if (obsKind == "rock_smash") "rock_smash" else "cut"
                    rt.groundEffects.add(ActiveGroundFx(fxName, ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 0.58f))
                }
                cutscenes.startSequence("hm_move", 0.68f) { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
            }
            "hm_flash" -> {
                cutscenes.startFlashSequence { modals.showDialogModal(ev.speaker, ev.text, ev.npcId) }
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
