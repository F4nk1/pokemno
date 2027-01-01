package com.pokemno.client.gdx.mobile

import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.input.InputAction
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.settings.MobileDpadMode
import com.pokemno.client.settings.MobileHudLayout
import kotlin.math.abs

/**
 * 4-way digital virtual D-Pad for mobile touchscreens.
 * Supports FIXED or FLOATING touch behavior, configurable opacity, scale, and left-handed mirror.
 */
class VirtualDpad(
    private val theme: ThemeEngine,
    private val router: InputRouter,
) : Table(), ThemeAware {

    private var layoutCfg: MobileHudLayout = MobileHudLayout()
    private var activeDirection: InputAction? = null
    private val centerLabel = ThemedLabel("+", FontRole.TITLE, theme)

    init {
        setSize(148f, 148f)
        centerLabel.setAlignment(Align.center)
        add(centerLabel).expand().center()

        addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                updateDirectionFromLocal(x, y)
                return true
            }

            override fun touchDragged(event: InputEvent, x: Float, y: Float, pointer: Int) {
                updateDirectionFromLocal(x, y)
            }

            override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                releaseActiveDirection()
            }
        })
        applyTheme(theme)
    }

    fun applyLayoutConfig(cfg: MobileHudLayout) {
        layoutCfg = cfg
        val size = 148f * cfg.dpadScale
        setSize(size, size)
        color.a = cfg.dpadOpacity
        val modeTag = if (cfg.dpadMode == MobileDpadMode.FLOATING) "FLOAT" else "D-PAD"
        centerLabel.setText(modeTag)
    }

    fun releaseActiveDirection() {
        activeDirection?.let { router.onTouchActionUp(it) }
        activeDirection = null
    }

    private fun updateDirectionFromLocal(localX: Float, localY: Float) {
        val dx = localX - width * 0.5f
        val dy = localY - height * 0.5f
        val deadzone = width * 0.12f
        val next = when {
            abs(dx) < deadzone && abs(dy) < deadzone -> null
            abs(dx) >= abs(dy) -> if (dx > 0f) InputAction.NAV_RIGHT else InputAction.NAV_LEFT
            else -> if (dy > 0f) InputAction.NAV_UP else InputAction.NAV_DOWN
        }
        if (next != activeDirection) {
            activeDirection?.let { router.onTouchActionUp(it) }
            activeDirection = next
            next?.let { router.onTouchActionDown(it) }
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.panelDrawable()
        centerLabel.applyTheme(theme)
    }
}

/**
 * Thumb-zone virtual A / B / Menu buttons for mobile play.
 */
class VirtualActionButtons(
    private val theme: ThemeEngine,
    private val router: InputRouter,
) : Table(), ThemeAware {

    private var layoutCfg: MobileHudLayout = MobileHudLayout()
    private val btnB = createTouchPadButton("B", InputAction.CANCEL)
    private val btnA = createTouchPadButton("A", InputAction.CONFIRM)
    private val btnMenu = createTouchPadButton("Menú", InputAction.MENU)

    init {
        defaults().pad(6f)
        add(btnMenu).colspan(2).height(42f).width(120f).row()
        add(btnB).size(56f)
        add(btnA).size(56f)
        pack()
        applyTheme(theme)
    }

    fun applyLayoutConfig(cfg: MobileHudLayout) {
        layoutCfg = cfg
        isVisible = cfg.showActionButtons
        color.a = cfg.actionButtonsOpacity
        setScale(cfg.actionButtonsScale)
    }

    private fun createTouchPadButton(label: String, action: InputAction): Table {
        val text = ThemedLabel(label, FontRole.UI_BODY, theme)
        text.setAlignment(Align.center)
        return Table().apply {
            add(text).expand().center()
            addListener(object : InputListener() {
                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    router.onTouchActionDown(action)
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    router.onTouchActionUp(action)
                }
            })
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        btnA.background = theme.buttonDrawable(isPrimary = true, isDanger = false, isSuccess = false, focused = false, enabled = true)
        btnB.background = theme.buttonDrawable(isPrimary = false, isDanger = true, isSuccess = false, focused = false, enabled = true)
        btnMenu.background = theme.buttonDrawable(isPrimary = false, isDanger = false, isSuccess = false, focused = false, enabled = true)
        com.pokemno.client.gdx.uikit.ModalWindow.propagateTheme(btnA, theme)
        com.pokemno.client.gdx.uikit.ModalWindow.propagateTheme(btnB, theme)
        com.pokemno.client.gdx.uikit.ModalWindow.propagateTheme(btnMenu, theme)
    }
}
