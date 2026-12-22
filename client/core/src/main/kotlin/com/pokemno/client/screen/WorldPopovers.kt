package com.pokemno.client.screen

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.utils.Align
import com.pokemno.client.PokemnoGame
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Manages anchored HUD popovers (party slot actions, social/follower picker, quick menu). */
internal class WorldPopovers(
    private val game: PokemnoGame,
    private val hudStage: Stage,
    private val tooltips: FloatingTooltipOverlay,
    private val modals: WorldModalRouter,
    private val onRefreshPartyStrip: () -> Unit,
    private val onShowToast: (String, Float) -> Unit,
) {
    var activePopover: Actor? = null
        private set
    var activePopoverKind: String = ""
        private set

    private val tmpVec2 = Vector2()

    fun close() {
        activePopover?.remove()
        activePopover = null
        activePopoverKind = ""
    }

    fun openPartySlot(anchor: Actor, idx: Int, mon: Pokemno.PokemonView) {
        val pop = Table().apply {
            background = game.skin.getDrawable("popover-bg")
            pad(8f)
            defaults().width(172f).height(30f).padBottom(3f)
        }
        pop.add(Label("${mon.nickname.ifBlank { mon.name }}  Nv.${mon.level}", game.skin, "tiny").apply { color = UiTheme.gold }).left().height(20f).padLeft(6f).row()
        pop.add(popoverItem("Ver ficha") { close(); modals.openPokemonSummary(mon) }).row()
        if (idx > 0) pop.add(popoverItem("Poner de líder") { close(); game.ws.sendReorderParty(idx, 0) }).row()
        pop.add(popoverItem(if (game.state.followerSlotIndex == idx && game.state.showFollower) "Seguidor activo ✓" else "Elegir como seguidor") {
            game.state.followerSlotIndex = idx; game.state.showFollower = true
            ClientPrefs.saveFrom(game.state, game.audio); onRefreshPartyStrip(); close()
            onShowToast("${mon.nickname.ifBlank { mon.name }} ahora te sigue.", 2.2f)
        }).row()
        val heal = game.state.bag.firstOrNull { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }
        val revive = game.state.bag.firstOrNull { it.isRevive && it.quantity > 0 }
        if (mon.hp == 0 && revive != null) pop.add(popoverItem("Revivir (${revive.name})") { close(); game.ws.sendUseOverworldItem(revive.itemId, mon.id) }).row()
        else if (mon.hp in 1 until mon.maxHp && heal != null) pop.add(popoverItem("Curar (${heal.name})") { close(); game.ws.sendUseOverworldItem(heal.itemId, mon.id) }).row()
        pop.add(popoverItem("Abrir Equipo [P]") { close(); modals.togglePartyModal() })
        showAnchored("party_$idx", anchor, pop, leftOf = true)
    }

    fun toggleSocial(anchor: Actor) {
        var pickingFollower = false
        val pop = Table().apply { background = game.skin.getDrawable("popover-bg"); pad(8f) }
        fun rebuild() {
            pop.clear(); pop.defaults().width(205f).height(30f).padBottom(3f)
            if (!pickingFollower) {
                pop.add(popoverItem("Jugadores en línea") { close(); modals.openPlayersModal() }).row()
                pop.add(popoverItem("Elegir Seguidor ▸") { pickingFollower = true; rebuild(); pop.pack() }).row()
                pop.add(popoverItem(if (game.state.showFollower) "Ocultar Seguidor" else "Mostrar Seguidor") {
                    game.state.showFollower = !game.state.showFollower; ClientPrefs.saveFrom(game.state, game.audio)
                    onRefreshPartyStrip(); close()
                    onShowToast(if (game.state.showFollower) "Seguidor activado." else "Seguidor oculto.", 1.8f)
                }).row()
                pop.add(popoverItem("Sistema de PC / Cajas") { close(); game.ws.sendRequestPc() })
            } else {
                pop.add(popoverItem("◂ Volver") { pickingFollower = false; rebuild(); pop.pack() }).row()
                game.state.party.forEachIndexed { idx, mon ->
                    val mark = if (idx == game.state.followerSlotIndex) " ✓" else ""
                    pop.add(popoverItem("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}$mark") {
                        game.state.followerSlotIndex = idx; game.state.showFollower = true
                        ClientPrefs.saveFrom(game.state, game.audio); onRefreshPartyStrip(); close()
                        onShowToast("${mon.nickname.ifBlank { mon.name }} ahora te sigue.", 2.0f)
                    }).row()
                }
            }
        }
        rebuild()
        showAnchored("social", anchor, pop, leftOf = false)
    }

    fun toggleMenu(anchor: Actor) {
        val pop = Table().apply { background = game.skin.getDrawable("popover-bg"); pad(8f); defaults().width(196f).height(30f).padBottom(3f) }
        pop.add(popoverItem("Equipo [P]") { close(); modals.togglePartyModal() }).row()
        pop.add(popoverItem("Mapa / Vuelo [M]") { close(); modals.togglePokenavModal() }).row()
        pop.add(popoverItem("Personalizar Avatar") { close(); modals.toggleAvatarModal() }).row()
        pop.add(popoverItem("Ajustes") { close(); modals.toggleSettingsModal() }).row()
        pop.add(popoverItem("Desatascar (Centro)") { close(); game.ws.sendFieldAction("unstuck") }).row()
        pop.add(popoverItem("Menú Principal [Esc]") { close(); modals.toggleEscapeMenu() }).row()
        pop.add(popoverItem("Salir de la Sala") { close(); modals.logoutToLobby() })
        showAnchored("menu", anchor, pop, leftOf = false)
    }

    private fun showAnchored(kind: String, anchor: Actor, content: Table, leftOf: Boolean) {
        if (activePopoverKind == kind) return close()
        close()
        tooltips.hide()
        content.pack()
        tmpVec2.set(0f, 0f)
        anchor.localToStageCoordinates(tmpVec2)
        val vw = hudStage.viewport.worldWidth
        val vh = hudStage.viewport.worldHeight
        val px = if (leftOf) (tmpVec2.x - content.width - 10f).coerceIn(10f, vw - content.width - 10f)
        else (tmpVec2.x + anchor.width - content.width).coerceIn(10f, vw - content.width - 10f)
        val py = if (leftOf) (tmpVec2.y + anchor.height / 2f - content.height / 2f).coerceIn(10f, vh - content.height - 10f)
        else (tmpVec2.y + anchor.height + 10f).coerceIn(10f, vh - content.height - 10f)
        content.setPosition(px, py)
        activePopover = content
        activePopoverKind = kind
        hudStage.addActor(content)
        content.toFront()
    }

    private fun popoverItem(label: String, action: () -> Unit): TextButton =
        TextButton(label, game.skin, "popover-row").apply {
            this.label.setAlignment(Align.left)
            addListener(object : ChangeListener() {
                override fun changed(event: ChangeEvent?, actor: Actor?) {
                    game.audio.playSfx("blip", 0.65f)
                    action()
                }
            })
        }
}
