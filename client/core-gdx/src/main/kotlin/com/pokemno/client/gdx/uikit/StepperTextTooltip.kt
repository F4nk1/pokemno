package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.TextInputTarget
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.platform.PlatformBridge

/**
 * PBH-style quantity picker:
 *  - UP / DOWN: ±1
 *  - LEFT / RIGHT: ±10
 *  - Touch/mouse buttons for comfortable mobile use
 */
class QuantityStepper(
    id: String,
    private val min: Int = 1,
    private val max: Int = 99,
    initial: Int = 1,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
    private val onValueChanged: (Int) -> Unit = {},
) : Table(), ThemeAware {

    var value: Int = initial.coerceIn(min, max)
        private set

    private val valueLabel = Label("", theme.labelStyle(FontRole.STATS_MONO))
    private val minusTenBtn: FocusableButton
    private val minusOneBtn: FocusableButton
    private val plusOneBtn: FocusableButton
    private val plusTenBtn: FocusableButton

    init {
        pad(6f)
        minusTenBtn = FocusableButton("$id:m10", "-10", theme, router, isMobile) { adjust(-10) }
        minusOneBtn = FocusableButton("$id:m1", "-1", theme, router, isMobile) { adjust(-1) }
        plusOneBtn = FocusableButton("$id:p1", "+1", theme, router, isMobile) { adjust(+1) }
        plusTenBtn = FocusableButton("$id:p10", "+10", theme, router, isMobile) { adjust(+10) }

        add(minusTenBtn).padRight(4f)
        add(minusOneBtn).padRight(8f)
        add(valueLabel).width(64f).padRight(8f)
        add(plusOneBtn).padRight(4f)
        add(plusTenBtn)

        refreshText()
        applyTheme(theme)
    }

    fun adjust(delta: Int) {
        val next = (value + delta).coerceIn(min, max)
        if (next != value) {
            value = next
            refreshText()
            onValueChanged(value)
        }
    }

    fun handleDirectional(action: InputAction): Boolean = when (action) {
        InputAction.NAV_UP -> { adjust(+1); true }
        InputAction.NAV_DOWN -> { adjust(-1); true }
        InputAction.NAV_RIGHT -> { adjust(+10); true }
        InputAction.NAV_LEFT -> { adjust(-10); true }
        else -> false
    }

    fun focusableButtons(): List<FocusableButton> =
        listOf(minusTenBtn, minusOneBtn, plusOneBtn, plusTenBtn)

    private fun refreshText() {
        valueLabel.setText("x$value")
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.panelDrawable()
        valueLabel.style = theme.labelStyle(FontRole.STATS_MONO, theme.palette.textPrimary)
        focusableButtons().forEach { it.applyTheme(theme) }
        invalidateHierarchy()
    }
}

/**
 * Text input field wired directly to InputRouter.textCapture and PlatformBridge soft IME.
 * While editing, WASD/M/I/Space shortcuts are suspended so typing never leaks to gameplay.
 */
class SafeTextField(
    override val fieldId: String,
    private val placeholder: String,
    private val maxLength: Int = 32,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val platformBridge: PlatformBridge,
    private val onSubmitted: (String) -> Unit = {},
) : Table(), TextInputTarget, ThemeAware {

    private val buffer = StringBuilder()
    var isEditing: Boolean = false
        private set

    val triggerButton: FocusableButton

    init {
        triggerButton = FocusableButton(
            focusId = fieldId,
            text = displayText(),
            theme = theme,
            router = router,
            isMobile = platformBridge.deviceProfile.isMobile,
        ) {
            beginEditing()
        }
        add(triggerButton).growX()
        applyTheme(theme)
    }

    val text: String
        get() = buffer.toString()

    fun beginEditing() {
        isEditing = true
        router.textCapture.beginCapture(this)
        platformBridge.setSoftKeyboardVisible(true)
        refreshDisplay()
    }

    fun stopEditing() {
        isEditing = false
        router.textCapture.endCapture(fieldId)
        platformBridge.setSoftKeyboardVisible(false)
        refreshDisplay()
    }

    override fun onCharacterTyped(ch: Char) {
        if (buffer.length < maxLength && !ch.isISOControl()) {
            buffer.append(ch)
            refreshDisplay()
        }
    }

    override fun onBackspace() {
        if (buffer.isNotEmpty()) {
            buffer.deleteCharAt(buffer.lastIndex)
            refreshDisplay()
        }
    }

    override fun onSubmit() {
        val result = buffer.toString()
        stopEditing()
        onSubmitted(result)
    }

    override fun onCancelEdit() {
        isEditing = false
        platformBridge.setSoftKeyboardVisible(false)
        refreshDisplay()
    }

    private fun displayText(): String = when {
        isEditing -> "${buffer}_"
        buffer.isEmpty() -> placeholder
        else -> buffer.toString()
    }

    private fun refreshDisplay() {
        triggerButton.setText(displayText())
    }

    override fun applyTheme(theme: ThemeEngine) {
        triggerButton.applyTheme(theme)
        invalidateHierarchy()
    }
}

/**
 * Tooltip panel (hover on Desktop, explicit '?' / info toggle on Mobile where hover doesn't exist).
 */
class TooltipOrSheet(
    private val theme: ThemeEngine,
) : Table(), ThemeAware {

    private val titleLabel = Label("", theme.labelStyle(FontRole.CAPTION))
    private val bodyLabel = Label("", theme.labelStyle(FontRole.CAPTION))

    init {
        isVisible = false
        pad(8f, 10f, 8f, 10f)
        bodyLabel.wrap = true
        add(titleLabel).left().padBottom(2f).row()
        add(bodyLabel).width(280f).left()
        applyTheme(theme)
    }

    fun showInfo(title: String, body: String) {
        titleLabel.setText("? $title")
        bodyLabel.setText(body)
        isVisible = true
        pack()
    }

    fun hideInfo() {
        isVisible = false
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.modalPanelDrawable()
        titleLabel.style = theme.labelStyle(FontRole.CAPTION, theme.palette.focusRing)
        bodyLabel.style = theme.labelStyle(FontRole.CAPTION, theme.palette.textPrimary)
        invalidateHierarchy()
    }
}
