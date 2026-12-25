package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Input
import com.pokemno.client.app.AutoLaunchConfig
import com.pokemno.client.domain.GameState
import com.pokemno.client.net.WsProtobufClient
import pokemno.v1.Pokemno

/** Handles keyboard shortcuts, directional movement, turn-in-place delay, and demo autopilot. */
internal class WorldInputController(
    private val state: GameState,
    private val maps: MapPack,
    private val ws: WsProtobufClient,
    private val rt: WorldRuntimeState,
    private val cutscenes: WorldCutscenes,
    private val hud: WorldHud,
    private val modals: WorldModalRouter,
    private val autoLaunch: AutoLaunchConfig?,
    private val demoPlayed: Boolean,
    private val onMarkDemoPlayed: () -> Unit,
) {
    private val demoQueue = ArrayDeque<Pair<Float, () -> Unit>>()
    private var demoTimer = 0f

    fun canMoveNow(): Boolean =
        modals.activeModal == null && !hud.chatOpen && !cutscenes.isRunning() &&
            rt.stepCooldown <= 0f && rt.turnDelayTimer <= 0f && !rt.playerStep.active

    private fun tryInteractWithFollower(): Boolean {
        val self = state.selfChar ?: return false
        if (!state.showFollower || !rt.followerVisible || state.surfing || state.biking || state.party.isEmpty()) return false
        if (rt.followerStepInterp.active) return false
        val (dx, dy) = when (self.facing) {
            Pokemno.Direction.DIRECTION_UP -> 0 to -1
            Pokemno.Direction.DIRECTION_DOWN -> 0 to 1
            Pokemno.Direction.DIRECTION_LEFT -> -1 to 0
            Pokemno.Direction.DIRECTION_RIGHT -> 1 to 0
            else -> 0 to 0
        }
        val tx = self.x + dx
        val ty = self.y + dy
        if (tx != rt.followerX || ty != rt.followerY) return false
        val meta = maps.metas[state.mapId]
        val nowMs = System.currentTimeMillis()
        val npcBlocking = meta?.npcs?.any { npc ->
            if (npc.flagKey.isNotBlank() && state.hiddenFlags.contains(npc.flagKey)) return@any false
            val pose = NpcMotion.evaluate(npc, nowMs, self.facing, isTalking = false, talkingFacing = "")
            kotlin.math.round(pose.renderX).toInt() == tx && kotlin.math.round(pose.renderY).toInt() == ty
        } == true
        if (npcBlocking) return false
        modals.interactWithFollower()
        return true
    }

    fun sendStep(dir: Pokemno.Direction) {
        val shiftHeld = Gdx.input.isKeyPressed(Input.Keys.SHIFT_LEFT) || Gdx.input.isKeyPressed(Input.Keys.SHIFT_RIGHT)
        val run = if (state.toggleRun) rt.isRunning else (rt.isRunning || shiftHeld)

        val self = state.selfChar
        if (self != null && !state.surfing && dir == Pokemno.Direction.DIRECTION_UP) {
            val door = maps.metas[state.mapId]?.doors?.firstOrNull { it.x == self.x && it.y == self.y - 1 }
            if (door != null) {
                cutscenes.startDoorEnterSequence(door, dir, run)
                return
            }
        }

        val expectedDur = MovementTimings.durationFor(run, state.surfing, state.biking, false)
        rt.stepCooldown = (expectedDur - 0.014f).coerceAtLeast(0.055f)
        ws.sendMoveStep(dir, run)
    }

    fun setupDemoAutopilot() {
        val role = autoLaunch?.demoRole ?: 0
        if (role !in 1..2 || demoPlayed) return
        onMarkDemoPlayed()
        if (role == 1) {
            demoQueue.add(0.8f to { if (state.selfChar?.hasStarter == false) ws.sendChooseStarter(0) })
            demoQueue.add(0.7f to {
                val style = Pokemno.AvatarStyle.newBuilder().setBase("brendan").setSkin(1).setHair(2).setOutfit(2).setAccent(1).setPants(1).build()
                state.selfAvatar = style; ws.sendUpdateAvatar(style)
            })
            demoQueue.add(0.6f to { sendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_DOWN) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.6f to {
                if (state.chatLog.none { it.text.contains("Ruta 101") }) ws.sendChat("¡Hola Jugador 2! ¿Vamos a explorar Hoenn?")
            })
            demoQueue.add(0.5f to {
                hud.refreshChatLines()
                hud.showToast("Listo: WASD mover · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila", 4.5f)
            })
        } else {
            demoQueue.add(1.0f to { if (state.selfChar?.hasStarter == false) ws.sendChooseStarter(1) })
            demoQueue.add(0.7f to {
                val style = Pokemno.AvatarStyle.newBuilder().setBase("may").setSkin(1).setHair(3).setOutfit(1).setAccent(2).setPants(2).build()
                state.selfAvatar = style; ws.sendUpdateAvatar(style)
            })
            demoQueue.add(0.6f to { sendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_DOWN) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.7f to {
                if (state.chatLog.none { it.text.contains("seguidores") }) ws.sendChat("¡Dale! Probemos seguidores, PvP e intercambio.")
            })
            demoQueue.add(0.5f to {
                hud.refreshChatLines()
                hud.showToast("Listo: WASD mover · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila", 4.5f)
            })
        }
    }

    fun update(delta: Float) {
        if (demoQueue.isNotEmpty()) {
            demoTimer += delta
            if (demoTimer >= demoQueue.first().first) {
                demoTimer = 0f
                demoQueue.removeFirst().second.invoke()
            }
        }
        handleKeyboard(delta)
    }

    private fun handleKeyboard(delta: Float) {
        if (rt.stepCooldown > 0f) rt.stepCooldown = (rt.stepCooldown - delta).coerceAtLeast(0f)
        if (rt.turnDelayTimer > 0f) rt.turnDelayTimer = (rt.turnDelayTimer - delta).coerceAtLeast(0f)
        if (hud.chatOpen) {
            if (Gdx.input.isKeyJustPressed(Input.Keys.ESCAPE)) hud.toggleChatBox()
            if (Gdx.input.isKeyJustPressed(Input.Keys.ENTER)) {
                val txt = hud.chatInputField?.text?.trim().orEmpty()
                if (txt.isNotEmpty()) {
                    ws.sendChat(txt)
                    hud.chatInputField?.text = ""
                }
            }
            return
        }
        val kbFocus = modals.activeModal?.stage?.keyboardFocus
        if (kbFocus is com.badlogic.gdx.scenes.scene2d.ui.TextField) {
            if (Gdx.input.isKeyJustPressed(Input.Keys.ESCAPE)) {
                kbFocus.stage?.keyboardFocus = null
            }
            return
        }
        if (cutscenes.isRunning()) return
        if (modals.consumeBattleConfigKeySuppression() || modals.isCapturingBattleConfigKey) return
        val isAcro = state.biking && (state.useAcroBike || (state.itemCount("ITEM_ACRO_BIKE") > 0 && state.itemCount("ITEM_MACH_BIKE") == 0))
        if (isAcro) {
            val wheelieKey = Gdx.input.isKeyPressed(Input.Keys.SHIFT_LEFT) || Gdx.input.isKeyPressed(Input.Keys.SHIFT_RIGHT)
            rt.acroWheelie = wheelieKey
            if (wheelieKey && !rt.playerStep.active && rt.acroBunnyHopTimer <= 0f) {
                rt.acroBunnyHopTimer = 0.24f
            }
        } else {
            rt.acroWheelie = false
        }
        if (state.toggleRun && !state.biking && (Gdx.input.isKeyJustPressed(Input.Keys.SHIFT_LEFT) || Gdx.input.isKeyJustPressed(Input.Keys.SHIFT_RIGHT))) {
            rt.isRunning = !rt.isRunning
            hud.showToast(if (rt.isRunning) "Correr: Activado" else "Correr: Desactivado", 1.3f)
        }
        if (modals.activeModal == null) {
            when {
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_1) -> { hud.triggerHotbarSlot(1); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_2) -> { hud.triggerHotbarSlot(2); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_3) -> { hud.triggerHotbarSlot(3); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_4) -> { hud.triggerHotbarSlot(4); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_5) -> { hud.triggerHotbarSlot(5); return }
            }
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.T) && modals.activeModal == null) return hud.toggleChatBox()
        if (Gdx.input.isKeyJustPressed(Input.Keys.P) && modals.activeModalKind != "starters") return modals.togglePartyModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.B) && modals.activeModalKind != "starters") return modals.toggleBagModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.M) && modals.activeModalKind != "starters") return modals.togglePokenavModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.N) && modals.activeModalKind != "starters") {
            if (modals.activeModalKind == "dex") modals.closeModal() else ws.sendRequestPokedex()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.C) && modals.activeModalKind != "starters") {
            if (modals.activeModalKind == "profile") modals.closeModal() else ws.sendRequestProfile()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.U) && modals.activeModalKind != "starters") {
            if (modals.activeModalKind == "players") modals.closeModal() else modals.openPlayersModal()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.F) && modals.activeModal == null) { ws.sendFieldAction("fish"); return }
        if (Gdx.input.isKeyJustPressed(Input.Keys.V) && modals.activeModal == null) { ws.sendFieldAction("bike"); return }
        if (Gdx.input.isKeyJustPressed(Input.Keys.L) && modals.activeModal == null && LightingProfile.isDarkCave(state.mapId)) {
            ws.sendFieldAction("flash")
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.E) || Gdx.input.isKeyJustPressed(Input.Keys.SPACE)) {
            if (modals.activeModalKind == "dialog" || modals.activeModalKind == "ferry") {
                modals.activeComicBubble?.advanceOrComplete() ?: modals.closeModal()
            } else if (modals.activeModal == null) {
                if (tryInteractWithFollower()) return
                ws.sendInteract(state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
            }
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.ESCAPE)) {
            if (hud.activePopover != null) hud.closePopover()
            else if (modals.activeModal != null && modals.activeModalKind != "starters") {
                rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; rt.talkingNpcAnchorX = null; rt.talkingNpcAnchorY = null; modals.closeModal()
            } else if (modals.activeModal == null) modals.toggleEscapeMenu()
            return
        }
        if (!canMoveNow()) return
        val dir = when {
            Gdx.input.isKeyPressed(Input.Keys.W) || Gdx.input.isKeyPressed(Input.Keys.UP) -> Pokemno.Direction.DIRECTION_UP
            Gdx.input.isKeyPressed(Input.Keys.S) || Gdx.input.isKeyPressed(Input.Keys.DOWN) -> Pokemno.Direction.DIRECTION_DOWN
            Gdx.input.isKeyPressed(Input.Keys.A) || Gdx.input.isKeyPressed(Input.Keys.LEFT) -> Pokemno.Direction.DIRECTION_LEFT
            Gdx.input.isKeyPressed(Input.Keys.D) || Gdx.input.isKeyPressed(Input.Keys.RIGHT) -> Pokemno.Direction.DIRECTION_RIGHT
            else -> null
        }
        if (dir != null) {
            val self = state.selfChar
            if (self != null && !rt.playerStep.active && !state.biking && !state.surfing && self.facing != dir && rt.stepCooldown <= 0f) {
                val justPressed = Gdx.input.isKeyJustPressed(Input.Keys.W) || Gdx.input.isKeyJustPressed(Input.Keys.UP) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.S) || Gdx.input.isKeyJustPressed(Input.Keys.DOWN) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.A) || Gdx.input.isKeyJustPressed(Input.Keys.LEFT) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.D) || Gdx.input.isKeyJustPressed(Input.Keys.RIGHT)
                if (justPressed) {
                    state.selfChar = self.toBuilder().setFacing(dir).build()
                    rt.turnDelayTimer = MovementTimings.TURN_DELAY_SEC
                    return
                }
            }
            sendStep(dir)
        }
    }
}
