package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.math.Vector3
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.utils.Scaling
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.pokemno.client.PokemnoGame
import com.pokemno.client.ui.AvatarModal
import com.pokemno.client.ui.ComicSpeechBubble
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.GameModals
import com.pokemno.client.ui.SocialModals
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Coordinates all WorldScreen modal windows, speech bubbles, and ferry/starter/party/bag dialogs. */
internal class WorldModalRouter(
    private val game: PokemnoGame,
    private val rt: WorldRuntimeState,
    private val hudStage: Stage,
    private val worldViewport: ExtendViewport,
    private val tileSize: Float,
    private val tooltips: FloatingTooltipOverlay,
    private val onClosePopover: () -> Unit,
    private val onShowToast: (String, Float) -> Unit,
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
        showModal("summary", GameModals.buildPokemonSummaryModal(
            game, mon,
            onRename = { nick -> game.ws.sendRenamePokemon(mon.id, nick) },
            onClose = { closeModal() },
        ))
    }

    fun openPlayersModal() {
        showModal("players", SocialModals.buildPlayersOnlineModal(
            game,
            onChallengePvp = { uid -> game.ws.sendChallengePvp(uid); closeModal() },
            onTrade = { uid -> game.ws.sendTradeRequest(uid); closeModal() },
            onClose = { closeModal() },
        ))
    }

    fun logoutToLobby() {
        val sess = game.state.session
        val url = game.state.serverUrl
        if (sess != null) game.ioExecutor.submit { game.api.logout(url, sess.refreshToken) }
        game.ws.disconnect()
        game.state.resetRoomState()
        game.showAuthRoomScreen()
    }

    fun toggleEscapeMenu() {
        if (activeModalKind == "escape") return closeModal()
        if (activeModalKind == "starters") return
        showModal("escape", GameModals.buildEscapeMenuModal(
            game,
            onParty = { closeModal(); togglePartyModal() },
            onBag = { closeModal(); toggleBagModal() },
            onProfile = { closeModal(); game.ws.sendRequestProfile() },
            onPokedex = { closeModal(); game.ws.sendRequestPokedex() },
            onAvatar = { closeModal(); toggleAvatarModal() },
            onPokenav = { closeModal(); togglePokenavModal() },
            onPlayers = { closeModal(); openPlayersModal() },
            onPc = { closeModal(); game.ws.sendRequestPc() },
            onSettings = { closeModal(); toggleSettingsModal() },
            onUnstuck = { closeModal(); game.ws.sendFieldAction("unstuck") },
            onLogout = { closeModal(); logoutToLobby() },
            onClose = { closeModal() },
        ))
    }

    fun showStarterModal(choices: List<Pokemno.StarterChoice>) {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.80f))
        }
        val window = Table().apply { background = game.skin.getDrawable("panel"); pad(26f) }
        window.add(Label("Elige tu compañero inicial", game.skin, "title")).padBottom(4f).row()
        window.add(Label("Elige el Pokémon que iniciará tu aventura en Hoenn.", game.skin, "muted")).padBottom(20f).row()

        val row = Table()
        choices.forEach { choice ->
            val card = Table().apply { background = game.skin.getDrawable("card"); pad(18f) }
            val tex = game.loadPokemonSprite(choice.speciesId, "front")
            if (tex != null) card.add(Image(tex).apply { setScaling(Scaling.fit) }).size(116f).padBottom(10f).row()
            else card.add(Label("#${choice.speciesId}", game.skin, "subtitle")).height(116f).padBottom(10f).row()
            card.add(Label(choice.name, game.skin, "subtitle")).padBottom(2f).row()
            card.add(Label("Nv. ${choice.level}  ·  BST ${choice.bst}", game.skin, "tiny")).padBottom(10f).row()

            val typesRow = Table()
            choice.typesList.forEach { t ->
                val bTex = UiTheme.typeBadgeTexture(t)
                if (bTex != null) typesRow.add(Image(bTex).apply { setScaling(Scaling.fit) }).size(56f, 24f).padRight(4f)
                else typesRow.add(Table().apply {
                    background = UiTheme.pillDrawable(UiTheme.typeColor(t)); pad(2f, 8f, 2f, 8f); add(Label(t, game.skin, "tiny"))
                }).padRight(4f)
            }
            card.add(typesRow).padBottom(16f).row()

            val pickBtn = TextButton("Elegir", game.skin, "primary")
            pickBtn.addListener(click { game.ws.sendChooseStarter(choice.slot); closeModal() })
            card.add(pickBtn).width(150f).height(36f)
            row.add(card).width(220f).pad(8f)
        }
        window.add(row)
        overlay.add(window).center()
        showModal("starters", overlay)
    }

    fun togglePartyModal() {
        if (activeModalKind == "party") return closeModal()
        if (activeModalKind == "starters") return

        val overlay = Table().apply { setFillParent(true); background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.76f)) }
        val window = Table().apply { background = game.skin.getDrawable("panel"); pad(20f) }
        val header = Table()
        UiTheme.iconImage("party", UiTheme.accentHover)?.let { header.add(it).size(20f).padRight(8f) }
        header.add(Label("Equipo (${game.state.party.size}/6)", game.skin, "subtitle")).expandX().left()
        val followerBtn = TextButton(if (game.state.showFollower) "Seguidor: ON" else "Seguidor: OFF", game.skin, if (game.state.showFollower) "primary" else "ghost")
        followerBtn.addListener(click {
            game.audio.playSfx("click")
            game.state.showFollower = !game.state.showFollower
            followerBtn.setText(if (game.state.showFollower) "Seguidor: ON" else "Seguidor: OFF")
            followerBtn.style = game.skin.get(if (game.state.showFollower) "primary" else "ghost", TextButton.TextButtonStyle::class.java)
            onShowToast(if (game.state.showFollower) "Pokémon seguidor activado." else "Pokémon seguidor oculto.", 1.8f)
        })
        header.add(followerBtn).height(28f).padRight(8f)
        val closeBtn = UiTheme.transparentIconButton(game.skin, "close", UiTheme.textMuted)
        closeBtn.addListener(click { closeModal() })
        header.add(closeBtn).size(30f)
        window.add(header).expandX().fillX().padBottom(12f).row()

        val list = Table().apply { top().left() }
        if (game.state.party.isEmpty()) {
            list.add(Label("Aún no tienes Pokémon. Habla con el Prof. Abedul en su laboratorio.", game.skin, "muted")).pad(18f)
        } else {
            val healItem = game.state.bag.firstOrNull { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }
            val reviveItem = game.state.bag.firstOrNull { it.isRevive && it.quantity > 0 }
            game.state.party.forEachIndexed { idx, mon ->
                val card = Table().apply { background = game.skin.getDrawable(if (mon.isShiny) "card-gold" else "card"); pad(10f, 14f, 10f, 14f) }
                (game.loadPokemonSprite(mon.speciesId, "icon") ?: game.loadPokemonSprite(mon.speciesId, "front"))?.let { icon ->
                    card.add(Image(icon).apply { setScaling(Scaling.fit) }).size(52f).padRight(12f)
                }
                val info = Table()
                val titleRow = Table()
                titleRow.add(Label(mon.nickname.ifBlank { mon.name }, game.skin, "medium")).left()
                if (mon.isShiny) UiTheme.iconImage("sparkle", UiTheme.gold)?.let { titleRow.add(it).size(13f).padLeft(5f) }
                UiTheme.statusBadge(mon.status)?.let { (code, col) ->
                    titleRow.add(Table().apply { background = UiTheme.pillDrawable(col); pad(1f, 5f, 1f, 5f); add(Label(code, game.skin, "tiny").apply { color = Color.WHITE }) }).padLeft(6f)
                }
                titleRow.add(Label("Nv. ${mon.level}", game.skin, "tiny")).padLeft(10f).left()
                info.add(titleRow).left().row()

                val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
                val hpRow = Table()
                hpRow.add(BattleHudWidgets.buildBar(hpRatio, UiTheme.hpColor(hpRatio), 190f, 7f)).padRight(8f)
                hpRow.add(Label("${mon.hp}/${mon.maxHp} PS", game.skin, "tiny"))
                info.add(hpRow).left().padTop(4f).row()

                if (mon.expToNext > 0) {
                    val expRatio = (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f)
                    info.add(BattleHudWidgets.buildBar(expRatio, UiTheme.blue, 190f, 3f)).left().padTop(3f).row()
                }
                val metaParts = listOfNotNull(mon.nature.takeIf { it.isNotBlank() }, mon.abilityName.takeIf { it.isNotBlank() }, mon.heldItemName.takeIf { it.isNotBlank() }?.let { "Objeto: $it" }).joinToString(" · ")
                if (metaParts.isNotBlank()) info.add(Label(metaParts, game.skin, "tiny").apply { color = UiTheme.textMuted }).left().padTop(3f).row()
                info.add(Label(mon.movesList.joinToString("  ·  ") { "${it.name} ${it.pp}/${it.maxPp}" }.ifBlank { "Sin movimientos" }, game.skin, "tiny")).left().padTop(3f)
                card.add(info).expandX().fillX().left()

                val actionsCol = Table().apply { defaults().padBottom(4f) }
                val summaryBtn = TextButton("Ficha", game.skin, "ghost")
                summaryBtn.addListener(click { openPokemonSummary(mon) })
                actionsCol.add(summaryBtn).width(84f).height(26f).row()
                if (idx > 0) {
                    val leadBtn = TextButton("Líder", game.skin, "accent")
                    leadBtn.addListener(click { game.ws.sendReorderParty(idx, 0) })
                    actionsCol.add(leadBtn).width(84f).height(26f).row()
                }
                if (mon.heldItemId.isNotBlank()) {
                    val unequipBtn = TextButton("Quitar obj.", game.skin, "ghost")
                    unequipBtn.addListener(click { game.ws.sendEquipItem("", mon.id) })
                    actionsCol.add(unequipBtn).width(84f).height(26f).row()
                }
                if (mon.hp == 0 && reviveItem != null) {
                    val revBtn = TextButton("Revivir", game.skin, "warning")
                    revBtn.addListener(click { game.ws.sendUseOverworldItem(reviveItem.itemId, mon.id) })
                    actionsCol.add(revBtn).width(84f).height(26f).row()
                } else if (mon.hp in 1 until mon.maxHp && healItem != null) {
                    val healBtn = TextButton("Curar", game.skin, "primary")
                    healBtn.addListener(click { game.ws.sendUseOverworldItem(healItem.itemId, mon.id) })
                    actionsCol.add(healBtn).width(84f).height(26f).row()
                }
                card.add(actionsCol).padLeft(10f).right()
                list.add(card).expandX().fillX().padBottom(8f).row()
            }
        }
        window.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(680f, 380f)
        overlay.add(window).center()
        showModal("party", overlay)
    }

    fun togglePokenavModal() {
        if (activeModalKind == "pokenav") return closeModal()
        if (activeModalKind == "starters") return
        showModal("pokenav", GameModals.buildPokenavModal(game, onFly = { rt.startFlySequence(it) }, onClose = { closeModal() }))
    }

    fun toggleSettingsModal() {
        if (activeModalKind == "settings") return closeModal()
        if (activeModalKind == "starters") return
        showModal("settings", GameModals.buildSettingsModal(game, onUnstuck = { game.ws.sendFieldAction("unstuck") }, onClose = { closeModal() }))
    }

    fun toggleBagModal() {
        if (activeModalKind == "bag") return closeModal()
        if (activeModalKind == "starters") return
        showModal("bag", GameModals.buildBagModal(
            game, tooltips = tooltips,
            onUseItem = { it ->
                if (it.itemId in setOf("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD", "ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")) {
                    game.ws.sendUseOverworldItem(it.itemId, ""); closeModal()
                } else {
                    val verb = when { it.isTm || it.category == "tm" -> "Enseñar"; it.isEvoStone -> "Evoluc."; else -> "Usar" }
                    showModal("picker", SocialModals.buildPartyPickerModal(
                        game, "$verb ${it.name}", verb,
                        onPick = { mon -> game.ws.sendUseOverworldItem(it.itemId, mon.id); closeModal() },
                        onClose = { closeModal() },
                    ))
                }
            },
            onEquipItem = { it ->
                showModal("picker", SocialModals.buildPartyPickerModal(
                    game, "Equipar ${it.name}", "Equipar",
                    onPick = { mon -> game.ws.sendEquipItem(it.itemId, mon.id); closeModal() },
                    onClose = { closeModal() },
                ))
            },
            onClose = { closeModal() },
        ))
    }

    fun toggleAvatarModal() {
        if (activeModalKind == "avatar") return closeModal()
        if (activeModalKind == "starters") return
        showModal("avatar", AvatarModal(
            uiSkin = game.skin, renderer = game.avatars, initialStyle = game.state.selfAvatar,
            onSave = { style ->
                game.state.selfAvatar = style
                game.ws.sendUpdateAvatar(style)
                closeModal()
                onShowToast("Apariencia actualizada.", 3.2f)
            },
            onClose = { closeModal() },
        ))
    }

    fun showDialogModal(speaker: String, text: String, npcId: String = "") {
        if (npcId.isNotBlank()) {
            rt.talkingNpcId = npcId
            rt.talkingNpcFacing = WorldRuntimeState.oppositeFacingString(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
        val bubble = ComicSpeechBubble(game, speaker, text, { projectSpeakerToHud(npcId) }) {
            rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; activeComicBubble = null; closeModal()
        }
        showModal("dialog", bubble)
        activeComicBubble = bubble
    }

    fun showFerryModal(prompt: Pokemno.FerryPrompt) {
        if (prompt.npcId.isNotBlank()) {
            rt.talkingNpcId = prompt.npcId
            rt.talkingNpcFacing = WorldRuntimeState.oppositeFacingString(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
        val promptTxt = if (prompt.vessel == "submarine") {
            "¡Ahoy! El submarino está listo para sumergirse rumbo a ${prompt.destName}. ¿Embarcamos ahora?"
        } else {
            "¡Ahoy, marinero! ¡Viento en popa hacia ${prompt.destName}! ¿Listo para zarpar?"
        }
        val bubble = ComicSpeechBubble(
            game = game,
            speaker = prompt.captainName.ifBlank { "Sr. Arenque" },
            fullText = promptTxt,
            speakerScreenProvider = { projectSpeakerToHud(prompt.npcId) },
            choices = listOf(
                "Zarpar hacia ${prompt.destName}" to {
                    closeModal(); rt.talkingNpcId = ""; rt.talkingNpcFacing = ""
                    rt.sailingVessel = prompt.vessel.ifBlank { "boat" }
                    rt.sailingDestName = prompt.destName.ifBlank { prompt.destMapId }
                    game.audio.playSfx("sail"); game.audio.playMusicById("MUS_SAILING")
                    rt.startSequence("ferry_sail", 1.85f) { rt.warpFadeAlpha = 1.0f; game.ws.sendConfirmFerry(prompt.npcId) }
                },
                "Ahora no" to { rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; closeModal() },
            ),
            onFinished = { rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; closeModal() },
        )
        showModal("ferry", bubble)
        activeComicBubble = bubble
    }

    private fun projectSpeakerToHud(npcId: String): Pair<Float, Float>? {
        val mapH = game.state.mapHeight.coerceAtLeast(1)
        val vis = game.maps.getVisuals(game.state.mapId)
        val npc = if (npcId.isNotBlank()) vis?.meta?.npcs?.firstOrNull { it.id == npcId } else null
        if (npc == null) return null
        tmpVec3.set(npc.x * tileSize + tileSize / 2f, (mapH - 1 - npc.y) * tileSize + tileSize * 1.45f, 0f)
        worldViewport.project(tmpVec3)
        tmpVec2.set(tmpVec3.x, Gdx.graphics.height - tmpVec3.y)
        hudStage.screenToStageCoordinates(tmpVec2)
        return tmpVec2.x to tmpVec2.y
    }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
