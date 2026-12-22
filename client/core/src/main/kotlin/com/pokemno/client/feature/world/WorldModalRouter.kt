package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.math.Vector3
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.avatar.AvatarRenderer
import com.pokemno.client.domain.GameState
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
import com.pokemno.client.net.ApiClient
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.ui.ComicSpeechBubble
import com.pokemno.client.ui.FloatingTooltipOverlay
import pokemno.v1.Pokemno
import java.util.concurrent.ExecutorService

/** Coordinates all overworld modal windows, speech bubbles, and feature modal transitions. */
internal class WorldModalRouter(
    private val skin: Skin,
    private val state: GameState,
    private val api: ApiClient,
    private val ws: WsProtobufClient,
    private val maps: MapPack,
    private val avatars: AvatarRenderer,
    private val assets: AssetStore,
    private val audio: AudioManager,
    private val ioExecutor: ExecutorService,
    private val isMobile: Boolean,
    private val rt: WorldRuntimeState,
    private val cutscenes: WorldCutscenes,
    private val hudStage: Stage,
    private val worldViewport: ExtendViewport,
    private val tileSize: Float,
    private val tooltips: FloatingTooltipOverlay,
    private val onClosePopover: () -> Unit,
    private val onShowToast: (String, Float) -> Unit,
    private val onLogoutToAuth: () -> Unit,
) {
    var activeModal: Actor? = null
        private set
    var activeModalKind: String = ""
        private set
    var activeComicBubble: ComicSpeechBubble? = null
        private set

    private val tmpVec3 = Vector3()
    private val tmpVec2 = Vector2()

    fun closeModal() {
        tooltips.hide()
        onClosePopover()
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
            skin = skin,
            assets = assets,
            audio = audio,
            mon = mon,
            onRename = { nick -> ws.sendRenamePokemon(mon.id, nick) },
            onClose = ::closeModal,
        ))
    }

    fun openPlayersModal() {
        showModal("players", PlayersModal.buildOnlineList(
            skin = skin,
            state = state,
            avatars = avatars,
            onChallengePvp = { uid -> ws.sendChallengePvp(uid); closeModal() },
            onTrade = { uid -> ws.sendTradeRequest(uid); closeModal() },
            onClose = ::closeModal,
        ))
    }

    fun openShopModal(shop: Pokemno.ShopOpened) {
        showModal("shop", ShopModal.build(
            skin = skin,
            state = state,
            shop = shop,
            onBuy = { id, qty -> ws.sendBuyItem(id, qty) },
            onSell = { id, qty -> ws.sendSellItem(id, qty) },
            onClose = ::closeModal,
        ))
    }

    fun openPcModal(pc: Pokemno.PcState) {
        showModal("pc", PcModal.build(
            skin = skin,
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
        showModal("dex", PokedexProfileModals.buildPokedexModal(skin, assets, dex, tooltips, ::closeModal))
    }

    fun openProfileModal(profile: Pokemno.TrainerProfile) {
        showModal("profile", PokedexProfileModals.buildProfileModal(skin, avatars, profile, ::closeModal))
    }

    fun openPvpChallengeModal(chal: Pokemno.PvpChallenge) {
        showModal("pvp", PlayersModal.buildPvpChallenge(
            skin = skin,
            chal = chal,
            onAccept = { ws.sendRespondPvp(chal.challengeId, true); closeModal() },
            onDecline = { ws.sendRespondPvp(chal.challengeId, false); closeModal() },
        ))
    }

    fun openMoveLearnModal(prompt: Pokemno.MoveLearnPrompt) {
        showModal("movelearn", PokemonSummaryModal.buildMoveLearnModal(skin, prompt) { slot ->
            ws.sendLearnMoveChoice(prompt.pokemonId, prompt.moveId, slot)
            closeModal()
        })
    }

    fun openTradeInviteModal(inv: Pokemno.TradeInvite) {
        showModal("trade_inv", TradeModal.buildInvite(
            skin = skin,
            inv = inv,
            onAccept = { ws.sendTradeRespond(inv.tradeId, true); closeModal() },
            onDecline = { ws.sendTradeRespond(inv.tradeId, false); closeModal() },
        ))
    }

    fun openTradeModal(trade: Pokemno.TradeState) {
        showModal("trade", TradeModal.build(
            skin = skin,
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
            skin = skin,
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
        showModal("starters", StarterModal.build(skin, assets, choices) { slot ->
            ws.sendChooseStarter(slot)
            closeModal()
        })
    }

    fun togglePartyModal() {
        if (activeModalKind == "party") return closeModal()
        if (activeModalKind == "starters") return
        showModal("party", PartyModal.build(
            skin = skin,
            state = state,
            assets = assets,
            audio = audio,
            onToggleFollower = { on -> onShowToast(if (on) "Pokémon seguidor activado." else "Pokémon seguidor oculto.", 1.8f) },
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
        showModal("pokenav", PokenavModal.build(skin, state, maps, onFly = { cutscenes.startFlySequence(it) }, onClose = ::closeModal))
    }

    fun toggleSettingsModal() {
        if (activeModalKind == "settings") return closeModal()
        if (activeModalKind == "starters") return
        showModal("settings", SettingsModal.build(skin, state, audio, isMobile, onUnstuck = { ws.sendFieldAction("unstuck") }, onClose = ::closeModal))
    }

    fun toggleBagModal() {
        if (activeModalKind == "bag") return closeModal()
        if (activeModalKind == "starters") return
        showModal("bag", BagModal.build(
            skin = skin,
            state = state,
            audio = audio,
            tooltips = tooltips,
            onUseItem = { it ->
                if (it.itemId in setOf("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD", "ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")) {
                    ws.sendUseOverworldItem(it.itemId, ""); closeModal()
                } else {
                    val verb = when { it.isTm || it.category == "tm" -> "Enseñar"; it.isEvoStone -> "Evoluc."; else -> "Usar" }
                    showModal("picker", PartyModal.buildPicker(
                        skin = skin, party = state.party, assets = assets, title = "$verb ${it.name}", actionLabel = verb,
                        onPick = { mon -> ws.sendUseOverworldItem(it.itemId, mon.id); closeModal() },
                        onClose = ::closeModal,
                    ))
                }
            },
            onEquipItem = { it ->
                showModal("picker", PartyModal.buildPicker(
                    skin = skin, party = state.party, assets = assets, title = "Equipar ${it.name}", actionLabel = "Equipar",
                    onPick = { mon -> ws.sendEquipItem(it.itemId, mon.id); closeModal() },
                    onClose = ::closeModal,
                ))
            },
            onClose = ::closeModal,
        ))
    }

    fun toggleAvatarModal() {
        if (activeModalKind == "avatar") return closeModal()
        if (activeModalKind == "starters") return
        showModal("avatar", AvatarModal(
            uiSkin = skin, renderer = avatars, initialStyle = state.selfAvatar,
            onSave = { style ->
                state.selfAvatar = style
                ws.sendUpdateAvatar(style)
                closeModal()
                onShowToast("Apariencia actualizada.", 3.2f)
            },
            onClose = ::closeModal,
        ))
    }

    fun showDialogModal(speaker: String, text: String, npcId: String = "") {
        if (npcId.isNotBlank()) {
            rt.talkingNpcId = npcId
            rt.talkingNpcFacing = WorldRuntimeState.oppositeFacingString(state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
        val bubble = ComicSpeechBubble(
            uiSkin = skin,
            textSpeedProvider = { state.textSpeed },
            onBlip = { audio.playSfx("blip", 0.7f) },
            speaker = speaker,
            fullText = text,
            speakerScreenProvider = { projectSpeakerToHud(npcId) },
            onFinished = { rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; activeComicBubble = null; closeModal() },
        )
        showModal("dialog", bubble)
        activeComicBubble = bubble
    }

    fun showFerryModal(prompt: Pokemno.FerryPrompt) {
        if (prompt.npcId.isNotBlank()) {
            rt.talkingNpcId = prompt.npcId
            rt.talkingNpcFacing = WorldRuntimeState.oppositeFacingString(state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
        val promptTxt = if (prompt.vessel == "submarine") {
            "¡Ahoy! El submarino está listo para sumergirse rumbo a ${prompt.destName}. ¿Embarcamos ahora?"
        } else {
            "¡Ahoy, marinero! ¡Viento en popa hacia ${prompt.destName}! ¿Listo para zarpar?"
        }
        val bubble = ComicSpeechBubble(
            uiSkin = skin,
            textSpeedProvider = { state.textSpeed },
            onBlip = { audio.playSfx("blip", 0.75f) },
            speaker = prompt.captainName.ifBlank { "Sr. Arenque" },
            fullText = promptTxt,
            speakerScreenProvider = { projectSpeakerToHud(prompt.npcId) },
            choices = listOf(
                "Zarpar hacia ${prompt.destName}" to {
                    closeModal(); rt.talkingNpcId = ""; rt.talkingNpcFacing = ""
                    cutscenes.startFerrySail(prompt.vessel, prompt.destName.ifBlank { prompt.destMapId }, prompt.npcId)
                },
                "Ahora no" to { rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; closeModal() },
            ),
            onFinished = { rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; closeModal() },
        )
        showModal("ferry", bubble)
        activeComicBubble = bubble
    }

    private fun projectSpeakerToHud(npcId: String): Pair<Float, Float>? {
        val mapH = state.mapHeight.coerceAtLeast(1)
        val vis = maps.getVisuals(state.mapId)
        val npc = if (npcId.isNotBlank()) vis?.meta?.npcs?.firstOrNull { it.id == npcId } else null
        if (npc == null) return null
        tmpVec3.set(npc.x * tileSize + tileSize / 2f, (mapH - 1 - npc.y) * tileSize + tileSize * 1.45f, 0f)
        worldViewport.project(tmpVec3)
        tmpVec2.set(tmpVec3.x, Gdx.graphics.height - tmpVec3.y)
        hudStage.screenToStageCoordinates(tmpVec2)
        return tmpVec2.x to tmpVec2.y
    }
}
