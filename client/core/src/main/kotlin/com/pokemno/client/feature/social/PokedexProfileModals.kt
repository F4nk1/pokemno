package com.pokemno.client.feature.social

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.avatar.AvatarRenderer
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** National Pokédex grid and Trainer Card / Badge Case modals. */
object PokedexProfileModals {
    fun buildPokedexModal(
        skin: Skin,
        assets: AssetStore,
        dex: Pokemno.PokedexState,
        tooltips: FloatingTooltipOverlay? = null,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        var searchQuery = ""
        var filterMode = "all"
        val searchField = TextField("", uiSkin).apply { messageText = "Buscar Pokémon..." }
        val (overlay, body) = ModalChrome.slateWindow(
            skin,
            "Pokédex Nacional",
            "pokeball",
            { tooltips?.hide(); onClose() },
            headerRight = Table().apply { add(searchField).width(190f).height(26f) },
        )

        val filterRow = Table().apply { left().padBottom(8f) }
        val gridHolder = Table()

        fun renderDexGrid() {
            tooltips?.hide()
            gridHolder.clear()
            val q = searchQuery.trim().lowercase()
            val entries = dex.entriesList.filter { e ->
                val matchesQ = q.isEmpty() || e.name.lowercase().contains(q) || e.speciesId.toString().contains(q)
                val matchesF = when (filterMode) {
                    "caught" -> e.caught
                    "shiny" -> e.shinyCaught
                    else -> true
                }
                matchesQ && matchesF
            }
            val grid = Table().apply { top().left() }
            if (entries.isEmpty()) {
                grid.add(Label("No hay registros que coincidan.", skin, "muted")).pad(20f)
            } else {
                entries.forEachIndexed { idx, entry ->
                    val styleBg = when {
                        entry.shinyCaught -> "dex-shiny"
                        entry.caught -> "dex-caught"
                        else -> "dex-seen"
                    }
                    val tile = Table().apply {
                        background = uiSkin.getDrawable(styleBg)
                        pad(4f)
                        touchable = Touchable.enabled
                    }
                    assets.loadPokemonSprite(entry.speciesId, "icon", entry.shinyCaught)?.let {
                        tile.add(Image(it).apply { setScaling(Scaling.fit) }).size(36f).row()
                    }
                    tile.add(Label(entry.speciesId.toString().padStart(3, '0'), skin, "tiny").apply {
                        color = if (entry.shinyCaught) UiTheme.gold else Color.WHITE
                    })
                    tile.addListener(object : ClickListener() {
                        override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                            if (pointer == -1) {
                                val tip = FloatingTooltipOverlay.buildPaperCard(skin, 195f) { inner ->
                                    inner.add(Label("#${entry.speciesId.toString().padStart(3, '0')} ${entry.name}", skin, "paper-bold")).row()
                                    if (entry.typesCount > 0) {
                                        inner.add(Label(entry.typesList.joinToString(" / "), skin, "paper")).row()
                                    }
                                    val st = when {
                                        entry.shinyCaught -> "Capturado ★ Variocolor"
                                        entry.caught -> "Capturado"
                                        else -> "Visto"
                                    }
                                    inner.add(Label(st, skin, "paper-muted"))
                                }
                                tooltips?.showAbove(tile, tip)
                            }
                        }
                        override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                            if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tile))) {
                                tooltips?.hideIfAnchor(tile)
                            }
                        }
                    })
                    grid.add(tile).size(62f, 58f).padRight(5f).padBottom(5f)
                    if ((idx + 1) % 9 == 0) grid.row()
                }
            }
            gridHolder.add(ScrollPane(grid, skin).apply { setScrollingDisabled(true, false) }).size(612f, 300f)
        }

        val fBtns = mutableListOf<Pair<String, TextButton>>()
        listOf("all" to "Todos (${dex.entriesCount})", "caught" to "Capturados (${dex.totalCaught})", "shiny" to "Shiny (${dex.totalShiny})").forEach { (k, lbl) ->
            val b = TextButton(lbl, skin, if (k == filterMode) "accent" else "default")
            fBtns.add(k to b)
            b.addListener(ModalChrome.click {
                filterMode = k
                fBtns.forEach { (bk, tb) ->
                    tb.style = skin.get(if (bk == filterMode) "accent" else "default", TextButton.TextButtonStyle::class.java)
                }
                renderDexGrid()
            })
            filterRow.add(b).height(26f).padRight(6f)
        }

        searchField.setTextFieldListener { tf, _ ->
            searchQuery = tf.text
            renderDexGrid()
        }

        body.pad(12f, 14f, 14f, 14f)
        body.add(filterRow).left().row()
        body.add(gridHolder).padBottom(10f).row()

        val footer = Table()
        fun progBox(lbl: String, num: Int, maxVal: Int, col: Color): Table {
            val t = Table()
            t.add(Label("$lbl: $num / $maxVal", skin, "tiny").apply { color = UiTheme.textSecondary }).left().padBottom(3f).row()
            val ratio = (num.toFloat() / maxVal.coerceAtLeast(1).toFloat()).coerceIn(0f, 1f)
            t.add(ModalChrome.statBar(ratio, col, 188f, 6f)).left()
            return t
        }
        footer.add(progBox("Vistos", dex.totalSeen, 1025, Color.WHITE)).padRight(18f)
        footer.add(progBox("Capturados", dex.totalCaught, 1025, Color.valueOf("4ADE80"))).padRight(18f)
        footer.add(progBox("Shiny", dex.totalShiny, 1025, UiTheme.gold))
        body.add(footer).left()

        renderDexGrid()
        return overlay
    }

    fun buildProfileModal(
        skin: Skin,
        avatars: AvatarRenderer,
        profile: Pokemno.TrainerProfile,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val (overlay, body) = ModalChrome.slateWindow(
            uiSkin,
            profile.username,
            "avatar",
            onClose,
            headerRight = Label("TARJETA DE ENTRENADOR · HOENN", uiSkin, "tiny").apply { color = UiTheme.gold },
        )

        body.pad(18f, 20f, 14f, 20f)
        val avFrame = Table().apply {
            background = uiSkin.getDrawable("slate-slot")
            pad(16f, 20f, 16f, 20f)
        }
        avatars.getFrame(profile.avatar, Pokemno.Direction.DIRECTION_DOWN, 0)?.let { frame ->
            avFrame.add(Image(TextureRegionDrawable(frame)).apply { setScaling(Scaling.fit) }).size(88f, 136f)
        }
        val info = Table().apply { defaults().left().padBottom(9f) }
        info.add(Label("Pokédex: ${profile.caughtCount} capturados (${profile.seenCount} vistos)", skin, "medium")).row()
        info.add(Label("Dinero: $${profile.money}", skin, "medium").apply { color = UiTheme.gold }).row()
        info.add(Label("Variocolor (Shiny): ${profile.shinyCount}", skin, "small").apply { color = UiTheme.amber }).row()
        val levelCaps = intArrayOf(15, 20, 24, 30, 34, 38, 45, 50, 100)
        val capLvl = levelCaps[profile.badgesCount.coerceIn(0, 8)]
        info.add(Label("Límite de Nivel (Obediencia): Nv. $capLvl", skin, "small").apply { color = UiTheme.accentHover }).row()
        info.add(Label("Medallas de Hoenn: ${profile.badgesCount} / 8", skin, "small").apply { color = UiTheme.textSecondary }).row()

        val topContent = Table()
        topContent.add(avFrame).padRight(22f)
        topContent.add(info).width(310f).top()
        body.add(topContent).padBottom(14f).row()

        val badgeCase = Table().apply {
            background = uiSkin.getDrawable("steel-header")
            pad(8f, 10f, 8f, 10f)
        }
        for (i in 0 until 8) {
            val badge = profile.badgesList.getOrNull(i)
            val slot = Table().apply {
                background = uiSkin.getDrawable(if (badge != null) "dex-caught" else "slate-slot")
                pad(4f)
            }
            if (badge != null) {
                UiTheme.iconImage("sparkle", UiTheme.gold)?.let { slot.add(it).size(18f).row() }
                slot.add(Label(badge.name.removePrefix("Medalla ").take(7), skin, "tiny").apply { color = Color.WHITE })
            } else {
                slot.add(Label("—", skin, "tiny").apply { color = UiTheme.textMuted })
            }
            badgeCase.add(slot).size(52f, 44f).padRight(if (i < 7) 6f else 0f)
        }
        body.add(badgeCase).expandX().fillX()
        return overlay
    }
}
