package com.pokemno.client.feature.world

import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table

/** Shared toast banner and popover host breaking the initialization cycle between [WorldModalRouter] and [WorldHud]. */
internal class WorldOverlaySink(uiSkin: Skin) {
    private val toastLabel = Label("", uiSkin, "small")
    val toastBox: Table = Table().apply {
        background = uiSkin.getDrawable("popover-bg")
        pad(7f, 16f, 7f, 16f)
        isVisible = false
        add(toastLabel)
    }
    private var toastTimer = 0f

    var activePopover: Actor? = null
    var activePopoverKind: String = ""

    fun showToast(text: String, seconds: Float = 3.2f) {
        toastLabel.setText(text)
        toastBox.isVisible = true
        toastTimer = seconds
    }

    fun updateToast(delta: Float) {
        if (toastTimer > 0f) {
            toastTimer -= delta
            if (toastTimer <= 0f) toastBox.isVisible = false
        }
    }

    fun closePopover() {
        activePopover?.remove()
        activePopover = null
        activePopoverKind = ""
    }
}
