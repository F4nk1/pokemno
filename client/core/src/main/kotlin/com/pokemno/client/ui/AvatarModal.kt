package com.pokemno.client.ui

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.avatar.AvatarPalettePresets
import com.pokemno.client.avatar.AvatarRenderer
import pokemno.v1.Pokemno

/**
 * Selector y personalizador minimalista de avatar (Bruno / Aura + Piel, Pelo, Ropa,
 * Detalles y Pantalón) con vista previa animada en vivo.
 */
class AvatarModal(
    private val uiSkin: Skin,
    private val renderer: AvatarRenderer,
    initialStyle: Pokemno.AvatarStyle,
    private val onSave: (Pokemno.AvatarStyle) -> Unit,
    private val onClose: () -> Unit,
) : Table(uiSkin) {
    private var draft: Pokemno.AvatarStyle.Builder = initialStyle.toBuilder()
    private var previewFacing = Pokemno.Direction.DIRECTION_DOWN
    private var previewTimer = 0f
    private val previewImg = Image().apply { setScaling(Scaling.fit) }
    private val controlsTable = Table()

    init {
        setFillParent(true)
        background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.78f))
        build()
        updatePreview()
    }

    private fun build() {
        val window = Table(uiSkin).apply {
            background = uiSkin.getDrawable("panel")
            pad(24f)
        }

        val header = Table()
        UiTheme.iconImage("avatar", UiTheme.accentHover)?.let {
            header.add(it).size(22f).padRight(10f)
        }
        header.add(Label("Apariencia del Entrenador", uiSkin, "subtitle")).expandX().left()
        val closeBtn = UiTheme.transparentIconButton(uiSkin, "close", UiTheme.textMuted)
        closeBtn.addListener(click { onClose() })
        header.add(closeBtn).size(32f)
        window.add(header).colspan(2).expandX().fillX().padBottom(18f).row()

        val previewBox = Table(uiSkin).apply {
            background = uiSkin.getDrawable("card")
            pad(20f)
        }
        previewBox.add(previewImg).size(128f, 200f).padBottom(14f).row()

        val rotateRow = Table()
        val rotLeft = UiTheme.transparentIconButton(uiSkin, "arrow_left", UiTheme.textSecondary)
        val rotRight = UiTheme.transparentIconButton(uiSkin, "arrow_right", UiTheme.textSecondary)
        val dirs = listOf(
            Pokemno.Direction.DIRECTION_DOWN,
            Pokemno.Direction.DIRECTION_LEFT,
            Pokemno.Direction.DIRECTION_UP,
            Pokemno.Direction.DIRECTION_RIGHT,
        )
        rotLeft.addListener(click {
            val idx = (dirs.indexOf(previewFacing) + 1) % dirs.size
            previewFacing = dirs[idx]
            updatePreview()
        })
        rotRight.addListener(click {
            val idx = (dirs.indexOf(previewFacing) + dirs.size - 1) % dirs.size
            previewFacing = dirs[idx]
            updatePreview()
        })
        rotateRow.add(rotLeft).size(34f).padRight(12f)
        rotateRow.add(Label("Rotar", uiSkin, "muted"))
        rotateRow.add(rotRight).size(34f).padLeft(12f)
        previewBox.add(rotateRow).row()

        val baseRow = Table().apply { padTop(14f) }
        lateinit var brendanBtn: TextButton
        lateinit var mayBtn: TextButton
        fun syncBaseBtns() {
            brendanBtn.style = uiSkin.get(if (draft.base != "may") "primary" else "default", TextButton.TextButtonStyle::class.java)
            mayBtn.style = uiSkin.get(if (draft.base == "may") "primary" else "default", TextButton.TextButtonStyle::class.java)
        }
        brendanBtn = TextButton("Bruno", uiSkin, if (draft.base != "may") "primary" else "default")
        mayBtn = TextButton("Aura", uiSkin, if (draft.base == "may") "primary" else "default")
        brendanBtn.addListener(click {
            draft.base = "brendan"
            draft.hair = 0
            syncBaseBtns()
            refreshControls()
            updatePreview()
        })
        mayBtn.addListener(click {
            draft.base = "may"
            draft.hair = 3
            syncBaseBtns()
            refreshControls()
            updatePreview()
        })
        baseRow.add(brendanBtn).width(86f).height(34f).padRight(8f)
        baseRow.add(mayBtn).width(86f).height(34f)
        previewBox.add(baseRow)

        refreshControls()

        window.add(previewBox).top().padRight(22f)
        window.add(controlsTable).width(390f).top().row()

        val footer = Table().apply { padTop(18f) }
        val cancelBtn = TextButton("Cancelar", uiSkin, "ghost")
        val saveBtn = TextButton("Guardar apariencia", uiSkin, "primary")
        cancelBtn.addListener(click { onClose() })
        saveBtn.addListener(click { onSave(draft.build()) })
        footer.add(cancelBtn).width(110f).height(38f).padRight(10f)
        footer.add(saveBtn).width(180f).height(38f)
        window.add(footer).colspan(2).right()

        add(window).center()
    }

    private fun refreshControls() {
        controlsTable.clear()
        controlsTable.defaults().left().fillX().padBottom(12f)
        addSwatchRow("Tono de piel", AvatarPalettePresets.skinSwatches, draft.skin) { draft.skin = it }
        addSwatchRow("Cabello", AvatarPalettePresets.hairSwatches, draft.hair) { draft.hair = it }
        addSwatchRow("Ropa principal", AvatarPalettePresets.outfitSwatches, draft.outfit) { draft.outfit = it }
        addSwatchRow("Detalles y gorra", AvatarPalettePresets.accentSwatches, draft.accent) { draft.accent = it }
        addSwatchRow("Pantalón", AvatarPalettePresets.pantsSwatches, draft.pants) { draft.pants = it }
    }

    private fun addSwatchRow(label: String, swatches: List<Color>, selectedIdx: Int, onPick: (Int) -> Unit) {
        val row = Table()
        row.add(Label(label, uiSkin, "muted")).left().padBottom(6f).row()
        val dots = Table()
        swatches.forEachIndexed { idx, col ->
            val isSel = idx == selectedIdx
            val border = if (isSel) Color.WHITE else Color(1f, 1f, 1f, 0.16f)
            val btn = TextButton("", uiSkin).apply {
                style = UiTheme.textButtonStyle(uiSkin.getFont("small-font"), col, col, col, border, col)
            }
            btn.addListener(click {
                onPick(idx)
                refreshControls()
                updatePreview()
            })
            dots.add(btn).size(if (isSel) 34f else 30f).padRight(8f)
        }
        row.add(dots).left()
        controlsTable.add(row).row()
    }

    override fun act(delta: Float) {
        super.act(delta)
        previewTimer += delta
        updatePreview()
    }

    private fun updatePreview() {
        val phase = ((previewTimer * 2.2f).toInt()) % 3
        val frame = renderer.getFrame(draft.build(), previewFacing, phase) ?: return
        previewImg.drawable = TextureRegionDrawable(frame)
    }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
