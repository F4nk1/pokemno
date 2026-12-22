package com.pokemno.client.feature.party

import com.badlogic.gdx.graphics.Color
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

/** Prof. Birch starter selection modal. */
object StarterModal {
    fun build(
        skin: Skin,
        assets: AssetStore,
        choices: List<Pokemno.StarterChoice>,
        onChoose: (Int) -> Unit,
    ): Table {
        val uiSkin = skin
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.80f))
        }
        val window = Table().apply {
            background = uiSkin.getDrawable("panel")
            pad(26f)
        }
        window.add(Label("Elige tu compañero inicial", uiSkin, "title")).padBottom(4f).row()
        window.add(Label("Elige el Pokémon que iniciará tu aventura en Hoenn.", uiSkin, "muted")).padBottom(20f).row()

        val row = Table()
        choices.forEach { choice ->
            val card = Table().apply {
                background = uiSkin.getDrawable("card")
                pad(18f)
            }
            val tex = assets.loadPokemonSprite(choice.speciesId, "front")
            if (tex != null) card.add(Image(tex).apply { setScaling(Scaling.fit) }).size(116f).padBottom(10f).row()
            else card.add(Label("#${choice.speciesId}", uiSkin, "subtitle")).height(116f).padBottom(10f).row()
            card.add(Label(choice.name, uiSkin, "subtitle")).padBottom(2f).row()
            card.add(Label("Nv. ${choice.level}  ·  BST ${choice.bst}", uiSkin, "tiny")).padBottom(10f).row()

            val typesRow = Table()
            choice.typesList.forEach { t ->
                val bTex = UiTheme.typeBadgeTexture(t)
                if (bTex != null) typesRow.add(Image(bTex).apply { setScaling(Scaling.fit) }).size(56f, 24f).padRight(4f)
                else typesRow.add(Table().apply {
                    background = UiTheme.pillDrawable(UiTheme.typeColor(t))
                    pad(2f, 8f, 2f, 8f)
                    add(Label(t, uiSkin, "tiny"))
                }).padRight(4f)
            }
            card.add(typesRow).padBottom(16f).row()

            val pickBtn = TextButton("Elegir", uiSkin, "primary")
            pickBtn.addListener(ModalChrome.click { onChoose(choice.slot) })
            card.add(pickBtn).width(150f).height(36f)
            row.add(card).width(220f).pad(8f)
        }
        window.add(row)
        overlay.add(window).center()
        return overlay
    }
}
