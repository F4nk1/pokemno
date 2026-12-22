package com.pokemno.client.feature.social

import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Real-time Pokémon trade invite and trade negotiation modals. */
object TradeModal {
    fun buildInvite(
        skin: Skin,
        inv: Pokemno.TradeInvite,
        onAccept: () -> Unit,
        onDecline: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(skin, "Solicitud de intercambio", "refresh", onDecline)
        win.add(Label("${inv.fromUsername} quiere intercambiar Pokémon contigo.", skin)).padBottom(16f).row()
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

    fun build(
        skin: Skin,
        assets: AssetStore,
        tr: Pokemno.TradeState,
        onSelectMon: (String) -> Unit,
        onConfirm: () -> Unit,
        onCancel: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(skin, "Intercambio con ${tr.partnerUsername}", "refresh", onCancel)
        val offersRow = Table()

        fun offerBox(title: String, mon: Pokemno.PokemonView?, confirmed: Boolean): Table {
            val box = Table(skin).apply {
                background = skin.getDrawable(if (confirmed) "card-accent" else "card")
                pad(14f)
            }
            box.add(Label(title, skin, "tiny")).padBottom(6f).row()
            if (mon != null && mon.speciesId > 0) {
                assets.loadPokemonSprite(mon.speciesId, "front", mon.isShiny)?.let {
                    box.add(Image(it).apply { setScaling(Scaling.fit) }).size(88f).padBottom(6f).row()
                }
                box.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}", skin, "medium")).row()
            } else {
                box.add(Label("Sin selección", skin, "muted")).height(106f).row()
            }
            box.add(Label(if (confirmed) "Confirmado" else "Esperando...", skin, "tiny").apply {
                color = if (confirmed) UiTheme.accentHover else UiTheme.textMuted
            }).padTop(6f)
            return box
        }

        offersRow.add(offerBox("Tu oferta", if (tr.hasMyOffer()) tr.myOffer else null, tr.myConfirmed)).width(230f).padRight(16f)
        offersRow.add(offerBox("Oferta de ${tr.partnerUsername}", if (tr.hasPartnerOffer()) tr.partnerOffer else null, tr.partnerConfirmed)).width(230f)
        win.add(offersRow).padBottom(14f).row()

        win.add(Label("Elige un Pokémon de tu equipo para ofrecer:", skin, "muted")).left().padBottom(6f).row()
        val partyRow = Table()
        tr.myPartyList.forEach { mon ->
            val selected = tr.hasMyOffer() && tr.myOffer.id == mon.id
            val btn = TextButton("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}", skin, if (selected) "primary" else "ghost")
            btn.addListener(ModalChrome.click { onSelectMon(mon.id) })
            partyRow.add(btn).height(30f).padRight(6f).padBottom(4f)
        }
        win.add(partyRow).left().padBottom(14f).row()

        val footer = Table()
        val cancelBtn = TextButton("Cancelar", skin, "danger")
        val confirmBtn = TextButton(if (tr.myConfirmed) "Confirmado" else "Confirmar", skin, "primary").apply {
            isDisabled = tr.myConfirmed || !tr.hasMyOffer() || !tr.hasPartnerOffer()
        }
        cancelBtn.addListener(ModalChrome.click(onCancel))
        confirmBtn.addListener(ModalChrome.click(onConfirm))
        footer.add(cancelBtn).width(120f).height(36f).padRight(10f)
        footer.add(confirmBtn).width(140f).height(36f)
        win.add(footer).right()
        return root
    }
}
