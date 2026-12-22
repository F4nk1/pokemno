package com.pokemno.client.feature.social

import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.avatar.AvatarRenderer
import com.pokemno.client.domain.GameState
import com.pokemno.client.ui.ModalChrome
import pokemno.v1.Pokemno

/** Online players list modal (PvP + Trade entrypoints) and incoming PvP challenge prompt. */
object PlayersModal {
    fun buildOnlineList(
        skin: Skin,
        state: GameState,
        avatars: AvatarRenderer,
        onChallengePvp: (String) -> Unit,
        onTrade: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(skin, "Entrenadores en el mapa", "users", onClose)
        val peers = state.remotePlayers.values.filter { it.mapId == state.mapId }
        val list = Table().apply { top().left() }
        if (peers.isEmpty()) {
            list.add(Label("No hay otros jugadores en este mapa ahora mismo.", skin, "muted")).pad(18f)
        } else {
            peers.forEach { rp ->
                val row = Table(skin).apply {
                    background = skin.getDrawable("card")
                    pad(10f, 14f, 10f, 14f)
                }
                avatars.getFrame(rp.avatar, Pokemno.Direction.DIRECTION_DOWN, 0)?.let { frame ->
                    row.add(Image(TextureRegionDrawable(frame)).apply { setScaling(Scaling.fit) }).size(34f, 48f).padRight(10f)
                }
                row.add(Label(rp.username, skin, "medium")).expandX().left()
                val pvpBtn = TextButton("PvP", skin, "warning")
                val trBtn = TextButton("Cambiar", skin, "primary")
                pvpBtn.addListener(ModalChrome.click { onChallengePvp(rp.userId) })
                trBtn.addListener(ModalChrome.click { onTrade(rp.userId) })
                row.add(pvpBtn).width(70f).height(30f).padRight(6f)
                row.add(trBtn).width(84f).height(30f)
                list.add(row).expandX().fillX().padBottom(8f).row()
            }
        }
        win.add(ScrollPane(list, skin).apply { setScrollingDisabled(true, false) }).size(480f, 260f)
        return root
    }

    fun buildPvpChallenge(
        skin: Skin,
        chal: Pokemno.PvpChallenge,
        onAccept: () -> Unit,
        onDecline: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(skin, "Desafío PvP", "sword", onDecline)
        win.add(Label("${chal.fromUsername} te ha desafiado a un combate amistoso.", skin)).padBottom(16f).row()
        val row = Table()
        val noBtn = TextButton("Rechazar", skin, "ghost")
        val yesBtn = TextButton("Aceptar", skin, "primary")
        noBtn.addListener(ModalChrome.click(onDecline))
        yesBtn.addListener(ModalChrome.click(onAccept))
        row.add(noBtn).width(120f).height(36f).padRight(10f)
        row.add(yesBtn).width(120f).height(36f)
        win.add(row)
        return root
    }
}
