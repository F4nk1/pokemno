package com.pokemno.client.feature.social

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Stack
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
    private const val NATIONAL_DEX_TOTAL = 1025

    private val HOENN_BADGES: List<Pair<String, String>> = listOf(
        "BADGE_STONE" to "Piedra",
        "BADGE_KNUCKLE" to "Puño",
        "BADGE_DYNAMO" to "Dinamo",
        "BADGE_HEAT" to "Calor",
        "BADGE_BALANCE" to "Equilibrio",
        "BADGE_FEATHER" to "Pluma",
        "BADGE_MIND" to "Mente",
        "BADGE_RAIN" to "Lluvia",
    )

    fun buildPokedexModal(
        skin: Skin,
        assets: AssetStore,
        dex: Pokemno.PokedexState,
        tooltips: FloatingTooltipOverlay? = null,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val bySpeciesId = dex.entriesList.associateBy { it.speciesId }
        val totalSpecies = maxOf(NATIONAL_DEX_TOTAL, dex.entriesList.maxOfOrNull { it.speciesId } ?: NATIONAL_DEX_TOTAL)
        var searchQuery = ""
        var filterMode = "all"
        val searchField = TextField("", uiSkin).apply { messageText = "Buscar Pokémon..." }
        val (overlay, body) = ModalChrome.slateWindow(
            uiSkin,
            "Pokédex Nacional",
            "pokeball",
            { tooltips?.hide(); onClose() },
            headerRight = Table().apply { add(searchField).width(190f).height(26f) },
        )

        val filterRow = Table().apply { left().padBottom(8f) }
        val gridHolder = Table()
        val pokeBallTex = UiTheme.itemIcon("ITEM_POKE_BALL")

        fun renderDexGrid() {
            tooltips?.hide()
            gridHolder.clear()
            val q = searchQuery.trim().lowercase()
            val speciesIds: List<Int> = when (filterMode) {
                "discovered" -> dex.entriesList.map { it.speciesId }.sorted()
                "caught" -> dex.entriesList.filter { it.caught }.map { it.speciesId }.sorted()
                "shiny" -> dex.entriesList.filter { it.shinyCaught }.map { it.speciesId }.sorted()
                else -> (1..totalSpecies).toList()
            }.filter { id ->
                if (q.isEmpty()) return@filter true
                val e = bySpeciesId[id]
                val numStr = id.toString()
                val paddedStr = numStr.padStart(3, '0')
                numStr.contains(q) || paddedStr.contains(q) || (e != null && e.name.lowercase().contains(q))
            }

            val grid = Table().apply { top().left() }
            if (speciesIds.isEmpty()) {
                grid.add(Label("No hay registros que coincidan.", uiSkin, "muted")).pad(20f)
            } else {
                speciesIds.forEachIndexed { idx, speciesId ->
                    val entry = bySpeciesId[speciesId]
                    val styleBg = when {
                        entry == null -> "slate-slot"
                        entry.shinyCaught -> "dex-shiny"
                        entry.caught -> "dex-caught"
                        else -> "dex-seen"
                    }
                    val tileStack = Stack().apply { touchable = Touchable.enabled }
                    val tile = Table().apply {
                        background = uiSkin.getDrawable(styleBg)
                        pad(4f)
                        touchable = Touchable.disabled
                    }
                    if (entry != null) {
                        assets.loadPokemonSprite(entry.speciesId, "icon", entry.shinyCaught)?.let { tex ->
                            tile.add(Image(tex).apply {
                                setScaling(Scaling.fit)
                                if (!entry.caught) color = Color(1f, 1f, 1f, 0.78f)
                            }).size(36f).row()
                        } ?: tile.add(Label("#$speciesId", uiSkin, "tiny").apply { color = UiTheme.textMuted }).height(36f).row()
                    } else {
                        // Light placeholder avoids decoding 1000+ textures on the GL thread in one frame
                        tile.add(Label("???", uiSkin, "small").apply {
                            color = Color(0.32f, 0.36f, 0.40f, 0.85f)
                        }).height(36f).center().row()
                    }
                    tile.add(Label(speciesId.toString().padStart(3, '0'), uiSkin, "tiny").apply {
                        color = when {
                            entry == null -> UiTheme.textMuted
                            entry.shinyCaught -> UiTheme.gold
                            entry.caught -> Color.WHITE
                            else -> UiTheme.textSecondary
                        }
                    })
                    tileStack.add(tile)

                    if (entry != null && entry.caught && pokeBallTex != null) {
                        val ballLayer = Table().apply {
                            top().right()
                            padTop(3f).padRight(3f)
                            touchable = Touchable.disabled
                        }
                        ballLayer.add(Image(pokeBallTex).apply { setScaling(Scaling.fit) }).size(12f)
                        tileStack.add(ballLayer)
                    }

                    tileStack.addListener(object : ClickListener() {
                        override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                            if (pointer == -1) {
                                val numLbl = "#${speciesId.toString().padStart(3, '0')}"
                                val tip = FloatingTooltipOverlay.buildPaperCard(uiSkin, 195f) { inner ->
                                    if (entry == null) {
                                        inner.add(Label("$numLbl · ???", uiSkin, "paper-bold")).row()
                                        inner.add(Label("Sin descubrir", uiSkin, "paper-muted"))
                                    } else {
                                        inner.add(Label("$numLbl ${entry.name}", uiSkin, "paper-bold")).row()
                                        if (entry.typesCount > 0) {
                                            inner.add(Label(entry.typesList.joinToString(" / "), uiSkin, "paper")).row()
                                        }
                                        val st = when {
                                            entry.shinyCaught -> "Capturado ★ Variocolor"
                                            entry.caught -> "Capturado"
                                            else -> "Visto"
                                        }
                                        inner.add(Label(st, uiSkin, "paper-muted"))
                                    }
                                }
                                tooltips?.showAbove(tileStack, tip)
                            }
                        }

                        override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                            if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tileStack))) {
                                tooltips?.hideIfAnchor(tileStack)
                            }
                        }
                    })
                    grid.add(tileStack).size(62f, 58f).padRight(5f).padBottom(5f)
                    if ((idx + 1) % 9 == 0) grid.row()
                }
            }
            gridHolder.add(ModalChrome.scrollable(grid, uiSkin)).size(612f, 300f)
        }

        val fBtns = mutableListOf<Pair<String, TextButton>>()
        listOf(
            "all" to "Todos ($totalSpecies)",
            "discovered" to "Descubiertos (${dex.entriesCount})",
            "caught" to "Capturados (${dex.totalCaught})",
            "shiny" to "Shiny (${dex.totalShiny})",
        ).forEach { (k, lbl) ->
            val b = TextButton(lbl, uiSkin, if (k == filterMode) "accent" else "default")
            fBtns.add(k to b)
            b.addListener(ModalChrome.click {
                filterMode = k
                fBtns.forEach { (bk, tb) ->
                    tb.style = uiSkin.get(if (bk == filterMode) "accent" else "default", TextButton.TextButtonStyle::class.java)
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
            t.add(Label("$lbl: $num / $maxVal", uiSkin, "tiny").apply { color = UiTheme.textSecondary }).left().padBottom(3f).row()
            val ratio = (num.toFloat() / maxVal.coerceAtLeast(1).toFloat()).coerceIn(0f, 1f)
            t.add(ModalChrome.statBar(ratio, col, 188f, 6f)).left()
            return t
        }
        footer.add(progBox("Vistos", dex.totalSeen, totalSpecies, UiTheme.textSecondary)).padRight(18f)
        footer.add(progBox("Capturados", dex.totalCaught, totalSpecies, UiTheme.accentHover)).padRight(18f)
        footer.add(progBox("Shiny", dex.totalShiny, totalSpecies, UiTheme.gold))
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
            headerRight = Label("TARJETA DE ENTRENADOR · HOENN", uiSkin, "tiny").apply { color = UiTheme.textSecondary },
        )

        body.pad(14f, 16f, 14f, 16f)
        val avFrame = Table().apply {
            background = uiSkin.getDrawable("slate-slot")
            pad(10f, 12f, 10f, 12f)
            center()
        }
        avatars.getFrame(profile.avatar, Pokemno.Direction.DIRECTION_DOWN, 0)?.let { frame ->
            avFrame.add(Image(TextureRegionDrawable(frame)).apply { setScaling(Scaling.fit) }).size(80f, 96f).center()
        }

        val levelCaps = intArrayOf(15, 20, 24, 30, 34, 38, 45, 50, 100)
        val capLvl = levelCaps[profile.badgesCount.coerceIn(0, 8)]

        fun statCell(label: String, value: String, valueColor: Color = UiTheme.textPrimary): Table = Table().apply {
            background = uiSkin.getDrawable("slate-slot")
            pad(6f, 10f, 6f, 10f)
            left()
            add(Label(label, uiSkin, "tiny").apply { color = UiTheme.textMuted }).left().row()
            add(Label(value, uiSkin, "medium").apply { color = valueColor }).left().padTop(1f)
        }

        val statsGrid = Table().apply { defaults().expandX().fillX() }
        statsGrid.add(statCell("Pokédex", "${profile.caughtCount} cap. · ${profile.seenCount} vis.")).width(174f).padRight(6f).padBottom(6f)
        statsGrid.add(statCell("Dinero", "$${profile.money}", UiTheme.textPrimary)).width(154f).padBottom(6f).row()
        statsGrid.add(statCell("Variocolor (Shiny)", "${profile.shinyCount}", UiTheme.gold)).width(174f).padRight(6f).padBottom(6f)
        statsGrid.add(statCell("Límite de Nivel", "Nv. $capLvl", UiTheme.accentHover)).width(154f).padBottom(6f).row()
        statsGrid.add(statCell("Medallas de Hoenn", "${profile.badgesCount} / 8", UiTheme.textPrimary)).colspan(2).fillX()

        val topContent = Table()
        topContent.add(avFrame).padRight(14f).top()
        topContent.add(statsGrid).top()
        body.add(topContent).padBottom(12f).row()

        val earnedById = profile.badgesList.associateBy { it.badgeId }
        val badgeCase = Table().apply {
            background = uiSkin.getDrawable("hud-pill")
            pad(8f, 10f, 8f, 10f)
        }
        val silhouetteTint = Color(0.12f, 0.14f, 0.16f, 0.55f)
        HOENN_BADGES.forEachIndexed { idx, (badgeId, shortName) ->
            val earned = earnedById[badgeId] ?: profile.badgesList.getOrNull(idx)?.takeIf { earnedById.isEmpty() }
            val slot = Table().apply {
                background = uiSkin.getDrawable("slate-slot")
                pad(4f, 3f, 4f, 3f)
                center()
            }
            UiTheme.badgeIcon(idx + 1)?.let { reg ->
                slot.add(Image(TextureRegionDrawable(reg)).apply {
                    setScaling(Scaling.fit)
                    if (earned == null) color = silhouetteTint
                }).size(28f).padBottom(2f).row()
            }
            val displayName = earned?.name?.removePrefix("Medalla ")?.take(8) ?: shortName.take(8)
            slot.add(Label(displayName, uiSkin, "tiny").apply {
                color = if (earned != null) UiTheme.textPrimary else UiTheme.textMuted
            })
            badgeCase.add(slot).size(56f, 52f).padRight(if (idx < 7) 5f else 0f)
        }
        body.add(badgeCase).expandX().fillX()
        return overlay
    }
}
