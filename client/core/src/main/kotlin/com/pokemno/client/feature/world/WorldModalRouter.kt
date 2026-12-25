package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.math.Vector3
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.pokemno.client.app.AppServices
import com.pokemno.client.feature.party.BagModal
import com.pokemno.client.feature.party.PartyModal
import com.pokemno.client.feature.party.PokenavModal
import com.pokemno.client.feature.party.PokemonSummaryModal
import com.pokemno.client.feature.party.SettingsModal
import com.pokemno.client.feature.party.StarterModal
import com.pokemno.client.feature.social.AvatarModal
import com.pokemno.client.feature.social.PcModal
import com.pokemno.client.feature.social.PlayersModal
import com.pokemno.client.feature.social.PokedexProfileModals
import com.pokemno.client.feature.social.ShopModal
import com.pokemno.client.feature.social.TradeModal
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.ui.ComicSpeechBubble
import com.pokemno.client.ui.FloatingTooltipOverlay
import pokemno.v1.Pokemno

/** Coordinates all overworld modal windows, speech bubbles, and feature modal transitions. */
internal class WorldModalRouter(
    services: AppServices,
    private val rt: WorldRuntimeState,
    private val cutscenes: WorldCutscenes,
    private val hudStage: Stage,
    private val worldViewport: ExtendViewport,
    private val tileSize: Float,
    private val tooltips: FloatingTooltipOverlay,
    private val overlay: WorldOverlaySink,
    private val onLogoutToAuth: () -> Unit,
) {
    private val uiSkin = services.skin
    private val state = services.state
    private val api = services.api
    private val ws = services.ws
    private val maps = services.maps
    private val avatars = services.avatars
    private val assets = services.assets
    private val uiAssets = services.uiAssets
    private val audio = services.audio
    private val ioExecutor = services.ioExecutor
    var activeModal: Actor? = null
        private set
    var activeModalKind: String = ""
        private set
    var activeComicBubble: ComicSpeechBubble? = null
        private set
    var isCapturingBattleConfigKey: Boolean = false
        private set
    private var suppressHotkeysThisFrame: Boolean = false
    private var battleConfigKeyListener: InputListener? = null
    var onHotbarChanged: () -> Unit = {}

    private val tmpVec3 = Vector3()
    private val tmpVec2 = Vector2()

    fun consumeBattleConfigKeySuppression(): Boolean {
        val was = suppressHotkeysThisFrame
        suppressHotkeysThisFrame = false
        return was
    }

    fun closeModal() {
        battleConfigKeyListener?.let { hudStage.removeCaptureListener(it) }
        battleConfigKeyListener = null
        isCapturingBattleConfigKey = false
        tooltips.hide()
        overlay.closePopover()
        activeModal?.remove()
        activeModal = null
        activeModalKind = ""
        activeComicBubble = null
    }

    fun showModal(kind: String, modal: Actor) {
        closeModal()
        activeModal = modal
        activeModalKind = kind
        hudStage.addActor(modal)
    }

    fun openPokemonSummary(mon: Pokemno.PokemonView) {
        showModal("summary", PokemonSummaryModal.build(
            skin = uiSkin,
            assets = assets,
            audio = audio,
            mon = mon,
            onRename = { nick -> ws.sendRenamePokemon(mon.id, nick) },
            onClose = ::closeModal,
        ))
    }

    fun openPlayersModal() {
        showModal("players", PlayersModal.buildOnlineList(
            skin = uiSkin,
            state = state,
            avatars = avatars,
            onChallengePvp = { uid -> ws.sendChallengePvp(uid); closeModal() },
            onTrade = { uid -> ws.sendTradeRequest(uid); closeModal() },
            onClose = ::closeModal,
        ))
    }

    fun openShopModal(shop: Pokemno.ShopOpened) {
        showModal("shop", ShopModal.build(
            skin = uiSkin,
            state = state,
            shop = shop,
            onBuy = { id, qty -> ws.sendBuyItem(id, qty) },
            onSell = { id, qty -> ws.sendSellItem(id, qty) },
            onClose = ::closeModal,
        ))
    }

    fun openPcModal(pc: Pokemno.PcState) {
        showModal("pc", PcModal.build(
            skin = uiSkin,
            assets = assets,
            audio = audio,
            pc = pc,
            onDeposit = { ws.sendDepositPokemon(it) },
            onWithdraw = { ws.sendWithdrawPokemon(it) },
            onRelease = { ws.sendReleasePokemon(it) },
            onSummary = ::openPokemonSummary,
            tooltips = tooltips,
            onClose = ::closeModal,
        ))
    }

    fun openPokedexModal(dex: Pokemno.PokedexState) {
        showModal("dex", PokedexProfileModals.buildPokedexModal(uiSkin, assets, dex, tooltips, ::closeModal))
    }

    fun openProfileModal(profile: Pokemno.TrainerProfile) {
        showModal("profile", PokedexProfileModals.buildProfileModal(uiSkin, avatars, profile, ::closeModal))
    }

    fun openPvpChallengeModal(chal: Pokemno.PvpChallenge) {
        showModal("pvp", PlayersModal.buildPvpChallenge(
            skin = uiSkin,
            chal = chal,
            onAccept = { ws.sendRespondPvp(chal.challengeId, true); closeModal() },
            onDecline = { ws.sendRespondPvp(chal.challengeId, false); closeModal() },
        ))
    }

    fun openMoveLearnModal(prompt: Pokemno.MoveLearnPrompt) {
        showModal("movelearn", PokemonSummaryModal.buildMoveLearnModal(uiSkin, prompt) { slot ->
            ws.sendLearnMoveChoice(prompt.pokemonId, prompt.moveId, slot)
            closeModal()
        })
    }

    fun openTradeInviteModal(inv: Pokemno.TradeInvite) {
        showModal("trade_inv", TradeModal.buildInvite(
            skin = uiSkin,
            inv = inv,
            onAccept = { ws.sendTradeRespond(inv.tradeId, true); closeModal() },
            onDecline = { ws.sendTradeRespond(inv.tradeId, false); closeModal() },
        ))
    }

    fun openTradeModal(trade: Pokemno.TradeState) {
        showModal("trade", TradeModal.build(
            skin = uiSkin,
            assets = assets,
            tr = trade,
            onSelectMon = { ws.sendTradeSelectMon(trade.tradeId, it) },
            onConfirm = { ws.sendTradeConfirm(trade.tradeId) },
            onCancel = { ws.sendTradeCancel(trade.tradeId) },
        ))
    }

    fun logoutToLobby() {
        val sess = state.session
        val url = state.serverUrl
        if (sess != null) ioExecutor.submit { api.logout(url, sess.refreshToken) }
        ws.disconnect()
        state.resetRoomState()
        onLogoutToAuth()
    }

    fun toggleEscapeMenu() {
        if (activeModalKind == "escape") return closeModal()
        if (activeModalKind == "starters") return
        showModal("escape", SettingsModal.buildEscapeMenu(
            skin = uiSkin,
            state = state,
            audio = audio,
            onParty = { closeModal(); togglePartyModal() },
            onBag = { closeModal(); toggleBagModal() },
            onProfile = { closeModal(); ws.sendRequestProfile() },
            onPokedex = { closeModal(); ws.sendRequestPokedex() },
            onAvatar = { closeModal(); toggleAvatarModal() },
            onPokenav = { closeModal(); togglePokenavModal() },
            onPlayers = { closeModal(); openPlayersModal() },
            onPc = { closeModal(); ws.sendRequestPc() },
            onSettings = { closeModal(); toggleSettingsModal() },
            onUnstuck = { closeModal(); ws.sendFieldAction("unstuck") },
            onLogout = { closeModal(); logoutToLobby() },
            onClose = ::closeModal,
        ))
    }

    fun showStarterModal(choices: List<Pokemno.StarterChoice>) {
        showModal("starters", StarterModal.build(uiSkin, assets, choices) { slot ->
            ws.sendChooseStarter(slot)
            closeModal()
        })
    }

    fun togglePartyModal() {
        if (activeModalKind == "party") return closeModal()
        if (activeModalKind == "starters") return
        showModal("party", PartyModal.build(
            skin = uiSkin,
            state = state,
            assets = assets,
            audio = audio,
            onToggleFollower = { on -> overlay.showToast(if (on) "Pokémon seguidor activado." else "Pokémon seguidor oculto.", 1.8f) },
            onSummary = ::openPokemonSummary,
            onMakeLead = { idx -> ws.sendReorderParty(idx, 0) },
            onUnequip = { id -> ws.sendEquipItem("", id) },
            onUseItem = { itemId, monId -> ws.sendUseOverworldItem(itemId, monId) },
            onClose = ::closeModal,
        ))
    }

    fun togglePokenavModal() {
        if (activeModalKind == "pokenav") return closeModal()
        if (activeModalKind == "starters") return
        showModal("pokenav", PokenavModal.build(uiSkin, state, maps, tooltips = tooltips, onFly = { cutscenes.startFlySequence(it) }, onClose = ::closeModal))
    }

    fun toggleSettingsModal() {
        if (activeModalKind == "settings") return closeModal()
        if (activeModalKind == "starters") return
        showModal(
            "settings",
            SettingsModal.build(
                uiSkin, state, audio,
                onUnstuck = { ws.sendFieldAction("unstuck") },
                onOpenBattleConfig = {
                    val (modal, keyConsumer) = com.pokemno.client.feature.battle.BattleConfigModal.build(
                        skin = uiSkin,
                        state = state,
                        audio = audio,
                        uiAssets = uiAssets,
                        onWaitingRebindChanged = { act -> isCapturingBattleConfigKey = act != null },
                        onClose = ::toggleSettingsModal,
                    )
                    showModal("battle_config", modal)
                    val listener = object : InputListener() {
                        override fun keyDown(event: InputEvent, keycode: Int): Boolean {
                            if (activeModalKind != "battle_config" || !isCapturingBattleConfigKey) return false
                            if (keyConsumer(keycode)) {
                                suppressHotkeysThisFrame = true
                                event.stop()
                                return true
                            }
                            return false
                        }
                    }
                    battleConfigKeyListener = listener
                    hudStage.addCaptureListener(listener)
                },
                onClose = ::closeModal,
            ),
        )
    }

    fun openItemTargetPicker(item: Pokemno.ItemView) {
        val verb = when {
            item.isTm || item.category == "tm" -> "Enseñar"
            item.isEvoStone -> "Evoluc."
            else -> "Usar"
        }
        showModal("picker", PartyModal.buildPicker(
            skin = uiSkin,
            party = state.party,
            assets = assets,
            title = "$verb ${item.name}",
            actionLabel = verb,
            onPick = { mon -> ws.sendUseOverworldItem(item.itemId, mon.id); closeModal() },
            onClose = ::closeModal,
        ))
    }

    fun toggleBagModal() {
        if (activeModalKind == "bag") return closeModal()
        if (activeModalKind == "starters") return
        showModal("bag", BagModal.build(
            skin = uiSkin,
            state = state,
            audio = audio,
            tooltips = tooltips,
            onUseItem = { it ->
                when {
                    it.itemId == "ITEM_TOWN_MAP" -> { closeModal(); togglePokenavModal() }
                    it.itemId in setOf("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD", "ITEM_MACH_BIKE", "ITEM_ACRO_BIKE") -> {
                        if (it.itemId == "ITEM_ACRO_BIKE") state.useAcroBike = true
                        else if (it.itemId == "ITEM_MACH_BIKE") state.useAcroBike = false
                        ws.sendUseOverworldItem(it.itemId, ""); closeModal()
                    }
                    else -> openItemTargetPicker(it)
                }
            },
            onEquipItem = { it ->
                showModal("picker", PartyModal.buildPicker(
                    skin = uiSkin, party = state.party, assets = assets, title = "Equipar ${it.name}", actionLabel = "Equipar",
                    onPick = { mon -> ws.sendEquipItem(it.itemId, mon.id); closeModal() },
                    onClose = ::closeModal,
                ))
            },
            onRegisterHotbar = { itemId, slotIdx ->
                if (slotIdx in state.hotbarSlots.indices) {
                    for (i in state.hotbarSlots.indices) {
                        if (state.hotbarSlots[i] == itemId) state.hotbarSlots[i] = ""
                    }
                    state.hotbarSlots[slotIdx] = itemId
                    state.hotbarInitialized = true
                    ClientPrefs.saveFrom(state, audio)
                    onHotbarChanged()
                    overlay.showToast("Objeto registrado en acceso rápido [${slotIdx + 1}].", 2.0f)
                }
            },
            onUnregisterHotbar = { slotIdx ->
                if (slotIdx in state.hotbarSlots.indices) {
                    state.hotbarSlots[slotIdx] = ""
                    state.hotbarInitialized = true
                    ClientPrefs.saveFrom(state, audio)
                    onHotbarChanged()
                    overlay.showToast("Acceso rápido [${slotIdx + 1}] liberado.", 1.8f)
                }
            },
            onClose = ::closeModal,
        ))
    }

    fun toggleAvatarModal() {
        if (activeModalKind == "avatar") return closeModal()
        if (activeModalKind == "starters") return
        showModal("avatar", AvatarModal(
            uiSkin = uiSkin, renderer = avatars, initialStyle = state.selfAvatar,
            onSave = { style ->
                state.selfAvatar = style
                ws.sendUpdateAvatar(style)
                closeModal()
                overlay.showToast("Apariencia actualizada.", 3.2f)
            },
            onClose = ::closeModal,
        ))
    }

    private fun beginTalkingNpc(npcId: String) {
        if (npcId.isBlank()) return
        rt.talkingNpcId = npcId
        rt.talkingNpcFacing = WorldRuntimeState.oppositeFacingString(state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        val npc = maps.metas[state.mapId]?.npcs?.firstOrNull { it.id == npcId }
        if (npc != null) {
            val pose = NpcMotion.evaluate(
                npc = npc,
                nowMs = System.currentTimeMillis(),
                playerFacingDir = state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN,
                isTalking = false,
                talkingFacing = "",
            )
            rt.talkingNpcAnchorX = pose.renderX
            rt.talkingNpcAnchorY = pose.renderY
        }
    }

    private fun clearTalkingNpc() {
        rt.talkingNpcId = ""
        rt.talkingNpcFacing = ""
        rt.talkingNpcAnchorX = null
        rt.talkingNpcAnchorY = null
    }

    fun interactWithFollower() {
        val self = state.selfChar ?: return
        val lead = state.party.getOrNull(state.followerSlotIndex) ?: state.party.firstOrNull() ?: return
        val facePlayer = WorldRuntimeState.oppositeFacingDir(self.facing)
        rt.followerFacing = facePlayer
        val meta = maps.metas[state.mapId]
        rt.followerInteractRoll = (rt.followerInteractRoll * 1103515245 + 12345) and 0x7FFFFFFF
        val result = FollowerInteraction.evaluate(
            mon = lead,
            mapMeta = meta,
            followerX = rt.followerX,
            followerY = rt.followerY,
            dayPhase = state.dayPhase,
            roll = rt.followerInteractRoll,
        )
        audio.playCry(lead.speciesId)
        rt.followerReaction = FollowerReactionAnim(result.reaction, facePlayer, duration = 0.90f)
        rt.groundEffects.add(
            ActiveGroundFx(
                kind = "follower_emote",
                tileX = rt.followerStepInterp.renderX,
                tileY = rt.followerStepInterp.renderY,
                duration = 1.45f,
                detail = result.emotion,
            ),
        )
        val displayName = lead.nickname.ifBlank { lead.name }.ifBlank { "Pokémon" }
        val bubble = ComicSpeechBubble(
            uiSkin = uiSkin,
            textSpeedProvider = { state.textSpeed },
            onBlip = { audio.playSfx("blip", 0.65f) },
            speaker = displayName,
            fullText = result.text,
            speakerScreenProvider = { projectTileToHud(rt.followerStepInterp.renderX, rt.followerStepInterp.renderY) },
            onFinished = { activeComicBubble = null; closeModal() },
        )
        showModal("dialog", bubble)
        activeComicBubble = bubble
    }

    fun showDialogModal(speaker: String, text: String, npcId: String = "") {
        beginTalkingNpc(npcId)
        val bubble = ComicSpeechBubble(
            uiSkin = uiSkin,
            textSpeedProvider = { state.textSpeed },
            onBlip = { audio.playSfx("blip", 0.7f) },
            speaker = speaker,
            fullText = text,
            speakerScreenProvider = { projectSpeakerToHud(npcId) },
            onFinished = { clearTalkingNpc(); activeComicBubble = null; closeModal() },
        )
        showModal("dialog", bubble)
        activeComicBubble = bubble
    }

    fun showFerryModal(prompt: Pokemno.FerryPrompt) {
        beginTalkingNpc(prompt.npcId)
        val promptTxt = if (prompt.vessel == "submarine") {
            "¡Ahoy! El submarino está listo para sumergirse rumbo a ${prompt.destName}. ¿Embarcamos ahora?"
        } else {
            "¡Ahoy, marinero! ¡Viento en popa hacia ${prompt.destName}! ¿Listo para zarpar?"
        }
        val bubble = ComicSpeechBubble(
            uiSkin = uiSkin,
            textSpeedProvider = { state.textSpeed },
            onBlip = { audio.playSfx("blip", 0.75f) },
            speaker = prompt.captainName.ifBlank { "Sr. Arenque" },
            fullText = promptTxt,
            speakerScreenProvider = { projectSpeakerToHud(prompt.npcId) },
            choices = listOf(
                "Zarpar hacia ${prompt.destName}" to {
                    closeModal(); clearTalkingNpc()
                    cutscenes.startFerrySail(prompt.vessel, prompt.destName.ifBlank { prompt.destMapId }, prompt.npcId)
                },
                "Ahora no" to { clearTalkingNpc(); closeModal() },
            ),
            onFinished = { clearTalkingNpc(); closeModal() },
        )
        showModal("ferry", bubble)
        activeComicBubble = bubble
    }

    private fun projectTileToHud(tx: Float, ty: Float): Pair<Float, Float> {
        val mapH = state.mapHeight.coerceAtLeast(1)
        tmpVec3.set(tx * tileSize + tileSize / 2f, (mapH - 1f - ty) * tileSize + tileSize * 1.45f, 0f)
        worldViewport.project(tmpVec3)
        tmpVec2.set(tmpVec3.x, Gdx.graphics.height - tmpVec3.y)
        hudStage.screenToStageCoordinates(tmpVec2)
        return tmpVec2.x to tmpVec2.y
    }

    private fun projectSpeakerToHud(npcId: String): Pair<Float, Float>? {
        val vis = maps.getVisuals(state.mapId)
        val npc = if (npcId.isNotBlank()) vis?.meta?.npcs?.firstOrNull { it.id == npcId } else null
        if (npc == null) return null
        val nx = if (rt.talkingNpcId == npcId && rt.talkingNpcAnchorX != null) rt.talkingNpcAnchorX!! else npc.x.toFloat()
        val ny = if (rt.talkingNpcId == npcId && rt.talkingNpcAnchorY != null) rt.talkingNpcAnchorY!! else npc.y.toFloat()
        return projectTileToHud(nx, ny)
    }
}
