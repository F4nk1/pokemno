package com.pokemno.client.ui

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener

/** Builds a [Table] with [skin] without shadowing `Table.getSkin()` inside the block. */
inline fun uiTable(skin: Skin, block: Table.() -> Unit): Table = Table(skin).apply(block)

/** Shared chrome helpers for PokeMMO-style slate and overlay modals. */
internal object ModalChrome {
    fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }

    fun slateWindow(
        skin: Skin,
        title: String,
        iconName: String,
        onClose: () -> Unit,
        headerRight: Actor? = null,
    ): Pair<Table, Table> {
        val uiSkin = skin
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.65f))
        }
        val win = Table().apply {
            background = uiSkin.getDrawable("slate-window")
            pad(0f)
        }
        val header = Table().apply {
            background = uiSkin.getDrawable("steel-header")
            pad(8f, 14f, 8f, 10f)
        }
        UiTheme.iconImage(iconName, Color.WHITE)?.let { header.add(it).size(18f).padRight(8f) }
        header.add(Label(title, uiSkin, "medium").apply { color = Color.WHITE }).expandX().left()
        if (headerRight != null) {
            header.add(headerRight).padRight(10f)
        }
        val closeBtn = UiTheme.transparentIconButton(uiSkin, "close", Color.WHITE)
        closeBtn.addListener(click(onClose))
        header.add(closeBtn).size(26f)
        win.add(header).expandX().fillX().row()

        val body = Table().apply { pad(14f, 16f, 16f, 16f) }
        win.add(body).expand().fill()
        overlay.add(win).center()
        return overlay to body
    }

    fun overlayWindow(uiSkin: Skin, title: String, iconName: String, onClose: () -> Unit): Pair<Table, Table> {
        val root = Table(uiSkin).apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.78f))
        }
        val window = Table(uiSkin).apply {
            background = uiSkin.getDrawable("panel")
            pad(20f)
        }
        val header = Table()
        UiTheme.iconImage(iconName, UiTheme.accentHover)?.let { header.add(it).size(20f).padRight(8f) }
        header.add(Label(title, uiSkin, "subtitle")).expandX().left()
        val closeBtn = UiTheme.transparentIconButton(uiSkin, "close", UiTheme.textMuted)
        closeBtn.addListener(click(onClose))
        header.add(closeBtn).size(30f)
        window.add(header).expandX().fillX().padBottom(12f).row()
        root.add(window).center()
        return root to window
    }

    fun statBar(ratio: Float, color: Color, width: Float, height: Float = 8f): Table {
        val c = ratio.coerceIn(0f, 1f)
        val box = Table().apply { background = UiTheme.solidDrawable(Color(0.05f, 0.07f, 0.10f, 0.92f)) }
        box.add(Table().apply { background = UiTheme.solidDrawable(color) }).width(width * c).height(height)
        box.add().width(width * (1f - c)).height(height)
        return box
    }
}
