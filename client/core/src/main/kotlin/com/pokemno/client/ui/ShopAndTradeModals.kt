package com.pokemno.client.ui

import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.PokemnoGame
import pokemno.v1.Pokemno

/** Shop, PvP challenge, Move Learn, Party Picker, Players Online, and Trade modals. */
object ShopAndTradeModals {
    fun buildShopModal(
        game: PokemnoGame,
        shop: Pokemno.ShopOpened,
        onBuy: (String, Int) -> Unit,
        onSell: (String, Int) -> Unit = { _, _ -> },
        onClose: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(game.skin, "${shop.shopName}  ·  $${shop.money}", "bag", onClose)
        var mode = "buy"
        val contentHolder = Table()
        val tabs = Table().apply { left() }

        fun renderList() {
            contentHolder.clear()
            val list = Table().apply { top().left() }
            if (mode == "buy") {
                shop.itemsList.forEach { item ->
                    val row = Table().apply {
                        background = game.skin.getDrawable("card")
                        pad(10f, 14f, 10f, 14f)
                    }
                    UiTheme.itemIcon(item.itemId)?.let { tex ->
                        row.add(Image(tex).apply { setScaling(Scaling.fit) }).size(32f).padRight(12f)
                    }
                    val info = Table()
                    info.add(Label(item.name, game.skin, "medium")).left().row()
                    info.add(Label("$${item.price} c/u", game.skin, "tiny")).left()
                    row.add(info).expandX().left()

                    val buy1 = TextButton("x1", game.skin, "primary").apply { isDisabled = shop.money < item.price }
                    val buy5 = TextButton("x5", game.skin, "ghost").apply { isDisabled = shop.money < item.price * 5 }
                    buy1.addListener(ModalChrome.click { onBuy(item.itemId, 1) })
                    buy5.addListener(ModalChrome.click { onBuy(item.itemId, 5) })
                    row.add(buy1).width(56f).height(30f).padRight(6f)
                    row.add(buy5).width(56f).height(30f)
                    list.add(row).expandX().fillX().padBottom(8f).row()
                }
            } else {
                val sellable = game.state.bag.filter { it.sellPrice > 0 && it.category != "key" && it.quantity > 0 }
                if (sellable.isEmpty()) {
                    list.add(Label("No tienes objetos vendibles en la mochila.", game.skin, "muted")).pad(16f)
                } else {
                    sellable.forEach { it ->
                        val row = Table().apply {
                            background = game.skin.getDrawable("card")
                            pad(10f, 14f, 10f, 14f)
                        }
                        UiTheme.itemIcon(it.itemId)?.let { tex ->
                            row.add(Image(tex).apply { setScaling(Scaling.fit) }).size(32f).padRight(12f)
                        }
                        val info = Table()
                        info.add(Label("${it.name} (x${it.quantity})", game.skin, "medium")).left().row()
                        info.add(Label("Venta: $${it.sellPrice} c/u", game.skin, "tiny").apply { color = UiTheme.gold }).left()
                        row.add(info).expandX().left()

                        val s1 = TextButton("Vender x1", game.skin, "warning")
                        s1.addListener(ModalChrome.click { onSell(it.itemId, 1) })
                        row.add(s1).width(96f).height(30f)
                        list.add(row).expandX().fillX().padBottom(8f).row()
                    }
                }
            }
            contentHolder.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(520f, 320f)
        }

        val buyTab = TextButton("Comprar", game.skin, "primary")
        val sellTab = TextButton("Vender", game.skin, "ghost")
        buyTab.addListener(ModalChrome.click {
            mode = "buy"
            buyTab.style = game.skin.get("primary", TextButton.TextButtonStyle::class.java)
            sellTab.style = game.skin.get("ghost", TextButton.TextButtonStyle::class.java)
            renderList()
        })
        sellTab.addListener(ModalChrome.click {
            mode = "sell"
            sellTab.style = game.skin.get("primary", TextButton.TextButtonStyle::class.java)
            buyTab.style = game.skin.get("ghost", TextButton.TextButtonStyle::class.java)
            renderList()
        })
        tabs.add(buyTab).width(105f).height(30f).padRight(8f)
        tabs.add(sellTab).width(105f).height(30f)
        win.add(tabs).left().padBottom(10f).row()
        win.add(contentHolder)
        renderList()
        return root
    }

    fun buildPvpChallengeModal(skin: Skin, chal: Pokemno.PvpChallenge, onAccept: () -> Unit, onDecline: () -> Unit): Table {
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

    fun buildMoveLearnModal(game: PokemnoGame, prompt: Pokemno.MoveLearnPrompt, onChoose: (Int) -> Unit): Table {
        val (root, win) = ModalChrome.overlayWindow(
            game.skin,
            "${prompt.pokemonName} quiere aprender ${prompt.moveName}",
            "sparkle",
            onClose = { onChoose(-1) },
        )
        val infoRow = Table().apply { padBottom(12f) }
        UiTheme.typeBadgeTexture(prompt.moveType)?.let {
            infoRow.add(Image(it).apply { setScaling(Scaling.fit) }).size(56f, 24f).padRight(8f)
        }
        val pwrTxt = if (prompt.power > 0) "Potencia ${prompt.power}" else "Estado"
        infoRow.add(Label("${prompt.moveName}  ·  $pwrTxt", game.skin, "medium"))
        win.add(infoRow).left().row()
        win.add(Label("Elige qué movimiento reemplazar:", game.skin, "muted")).left().padBottom(10f).row()

        prompt.currentMovesList.forEach { mv ->
            val btn = TextButton("${mv.name}  (${mv.moveType} · PP ${mv.pp}/${mv.maxPp})", game.skin, "default")
            btn.addListener(ModalChrome.click { onChoose(mv.slot) })
            win.add(btn).width(420f).height(38f).padBottom(6f).row()
        }
        val skip = TextButton("No aprender ${prompt.moveName}", game.skin, "ghost")
        skip.addListener(ModalChrome.click { onChoose(-1) })
        win.add(skip).width(260f).height(34f).padTop(8f)
        return root
    }

    fun buildPartyPickerModal(
        game: PokemnoGame,
        title: String,
        actionLabel: String,
        onPick: (Pokemno.PokemonView) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(game.skin, title, "party", onClose)
        val list = Table().apply { top().left() }
        game.state.party.forEach { mon ->
            val row = Table(game.skin).apply {
                background = game.skin.getDrawable("card")
                pad(8f, 12f, 8f, 12f)
            }
            game.loadPokemonSprite(mon.speciesId, "icon")?.let {
                row.add(Image(it).apply { setScaling(Scaling.fit) }).size(40f).padRight(10f)
            }
            val held = if (mon.heldItemId.isNotBlank()) " · Equipado" else ""
            row.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}$held", game.skin, "medium")).expandX().left()
            val pick = TextButton(actionLabel, game.skin, "primary")
            pick.addListener(ModalChrome.click { onPick(mon) })
            row.add(pick).width(92f).height(30f)
            list.add(row).expandX().fillX().padBottom(6f).row()
        }
        win.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(460f, 260f)
        return root
    }

    fun buildPlayersOnlineModal(
        game: PokemnoGame,
        onChallengePvp: (String) -> Unit,
        onTrade: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(game.skin, "Entrenadores en el mapa", "users", onClose)
        val peers = game.state.remotePlayers.values.filter { it.mapId == game.state.mapId }
        val list = Table().apply { top().left() }
        if (peers.isEmpty()) {
            list.add(Label("No hay otros jugadores en este mapa ahora mismo.", game.skin, "muted")).pad(18f)
        } else {
            peers.forEach { rp ->
                val row = Table(game.skin).apply {
                    background = game.skin.getDrawable("card")
                    pad(10f, 14f, 10f, 14f)
                }
                game.avatars.getFrame(rp.avatar, Pokemno.Direction.DIRECTION_DOWN, 0)?.let { frame ->
                    row.add(Image(TextureRegionDrawable(frame)).apply { setScaling(Scaling.fit) }).size(34f, 48f).padRight(10f)
                }
                row.add(Label(rp.username, game.skin, "medium")).expandX().left()
                val pvpBtn = TextButton("PvP", game.skin, "warning")
                val trBtn = TextButton("Cambiar", game.skin, "primary")
                pvpBtn.addListener(ModalChrome.click { onChallengePvp(rp.userId) })
                trBtn.addListener(ModalChrome.click { onTrade(rp.userId) })
                row.add(pvpBtn).width(70f).height(30f).padRight(6f)
                row.add(trBtn).width(84f).height(30f)
                list.add(row).expandX().fillX().padBottom(8f).row()
            }
        }
        win.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(480f, 260f)
        return root
    }

    fun buildTradeInviteModal(skin: Skin, inv: Pokemno.TradeInvite, onAccept: () -> Unit, onDecline: () -> Unit): Table {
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

    fun buildTradeModal(
        game: PokemnoGame,
        tr: Pokemno.TradeState,
        onSelectMon: (String) -> Unit,
        onConfirm: () -> Unit,
        onCancel: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(game.skin, "Intercambio con ${tr.partnerUsername}", "refresh", onCancel)
        val offersRow = Table()

        fun offerBox(title: String, mon: Pokemno.PokemonView?, confirmed: Boolean): Table {
            val box = Table(game.skin).apply {
                background = game.skin.getDrawable(if (confirmed) "card-accent" else "card")
                pad(14f)
            }
            box.add(Label(title, game.skin, "tiny")).padBottom(6f).row()
            if (mon != null && mon.speciesId > 0) {
                game.loadPokemonSprite(mon.speciesId, "front", mon.isShiny)?.let {
                    box.add(Image(it).apply { setScaling(Scaling.fit) }).size(88f).padBottom(6f).row()
                }
                box.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}", game.skin, "medium")).row()
            } else {
                box.add(Label("Sin selección", game.skin, "muted")).height(106f).row()
            }
            box.add(Label(if (confirmed) "Confirmado" else "Esperando...", game.skin, "tiny").apply {
                color = if (confirmed) UiTheme.accentHover else UiTheme.textMuted
            }).padTop(6f)
            return box
        }

        offersRow.add(offerBox("Tu oferta", if (tr.hasMyOffer()) tr.myOffer else null, tr.myConfirmed)).width(230f).padRight(16f)
        offersRow.add(offerBox("Oferta de ${tr.partnerUsername}", if (tr.hasPartnerOffer()) tr.partnerOffer else null, tr.partnerConfirmed)).width(230f)
        win.add(offersRow).padBottom(14f).row()

        win.add(Label("Elige un Pokémon de tu equipo para ofrecer:", game.skin, "muted")).left().padBottom(6f).row()
        val partyRow = Table()
        tr.myPartyList.forEach { mon ->
            val selected = tr.hasMyOffer() && tr.myOffer.id == mon.id
            val btn = TextButton("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}", game.skin, if (selected) "primary" else "ghost")
            btn.addListener(ModalChrome.click { onSelectMon(mon.id) })
            partyRow.add(btn).height(30f).padRight(6f).padBottom(4f)
        }
        win.add(partyRow).left().padBottom(14f).row()

        val footer = Table()
        val cancelBtn = TextButton("Cancelar", game.skin, "danger")
        val confirmBtn = TextButton(if (tr.myConfirmed) "Confirmado" else "Confirmar", game.skin, "primary").apply {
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
