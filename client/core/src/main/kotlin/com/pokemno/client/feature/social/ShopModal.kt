package com.pokemno.client.feature.social

import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.domain.GameState
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Poké Mart buy & sell shop modal. */
object ShopModal {
    fun build(
        skin: Skin,
        state: GameState,
        shop: Pokemno.ShopOpened,
        onBuy: (String, Int) -> Unit,
        onSell: (String, Int) -> Unit = { _, _ -> },
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val (root, win) = ModalChrome.overlayWindow(uiSkin, "${shop.shopName}  ·  $${shop.money}", "bag", onClose)
        var mode = "buy"
        val contentHolder = Table()
        val tabs = Table().apply { left() }

        fun renderList() {
            contentHolder.clear()
            val list = Table().apply { top().left() }
            if (mode == "buy") {
                shop.itemsList.forEach { item ->
                    val row = Table().apply {
                        background = uiSkin.getDrawable("card")
                        pad(10f, 14f, 10f, 14f)
                    }
                    UiTheme.itemIcon(item.itemId)?.let { tex ->
                        row.add(Image(tex).apply { setScaling(Scaling.fit) }).size(32f).padRight(12f)
                    }
                    val info = Table()
                    info.add(Label(item.name, uiSkin, "medium")).left().row()
                    info.add(Label("$${item.price} c/u", uiSkin, "tiny")).left()
                    row.add(info).expandX().left()

                    val buy1 = TextButton("x1", uiSkin, "primary").apply { isDisabled = shop.money < item.price }
                    val buy5 = TextButton("x5", uiSkin, "ghost").apply { isDisabled = shop.money < item.price * 5 }
                    buy1.addListener(ModalChrome.click { onBuy(item.itemId, 1) })
                    buy5.addListener(ModalChrome.click { onBuy(item.itemId, 5) })
                    row.add(buy1).width(56f).height(30f).padRight(6f)
                    row.add(buy5).width(56f).height(30f)
                    list.add(row).expandX().fillX().padBottom(8f).row()
                }
            } else {
                val sellable = state.bag.filter { it.sellPrice > 0 && it.category != "key" && it.quantity > 0 }
                if (sellable.isEmpty()) {
                    list.add(Label("No tienes objetos vendibles en la mochila.", uiSkin, "muted")).pad(16f)
                } else {
                    sellable.forEach { it ->
                        val row = Table().apply {
                            background = uiSkin.getDrawable("card")
                            pad(10f, 14f, 10f, 14f)
                        }
                        UiTheme.itemIcon(it.itemId)?.let { tex ->
                            row.add(Image(tex).apply { setScaling(Scaling.fit) }).size(32f).padRight(12f)
                        }
                        val info = Table()
                        info.add(Label("${it.name} (x${it.quantity})", uiSkin, "medium")).left().row()
                        info.add(Label("Venta: $${it.sellPrice} c/u", uiSkin, "tiny").apply { color = UiTheme.gold }).left()
                        row.add(info).expandX().left()

                        val s1 = TextButton("Vender x1", uiSkin, "warning")
                        s1.addListener(ModalChrome.click { onSell(it.itemId, 1) })
                        row.add(s1).width(96f).height(30f)
                        list.add(row).expandX().fillX().padBottom(8f).row()
                    }
                }
            }
            contentHolder.add(ScrollPane(list, uiSkin).apply { setScrollingDisabled(true, false) }).size(520f, 320f)
        }

        val buyTab = TextButton("Comprar", uiSkin, "primary")
        val sellTab = TextButton("Vender", uiSkin, "ghost")
        buyTab.addListener(ModalChrome.click {
            mode = "buy"
            buyTab.style = uiSkin.get("primary", TextButton.TextButtonStyle::class.java)
            sellTab.style = uiSkin.get("ghost", TextButton.TextButtonStyle::class.java)
            renderList()
        })
        sellTab.addListener(ModalChrome.click {
            mode = "sell"
            sellTab.style = uiSkin.get("primary", TextButton.TextButtonStyle::class.java)
            buyTab.style = uiSkin.get("ghost", TextButton.TextButtonStyle::class.java)
            renderList()
        })
        tabs.add(buyTab).width(105f).height(30f).padRight(8f)
        tabs.add(sellTab).width(105f).height(30f)
        win.add(tabs).left().padBottom(10f).row()
        win.add(contentHolder)
        renderList()
        return root
    }
}
