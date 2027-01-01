package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.constants.OptionsTextSpeed
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.i18n.TextExpander
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode

/**
 * Horizontal or vertical tab strip navigable via Q/E, Gamepad L1/R1, or direct touch/click.
 * Dynamically shifts the active ButtonTone.PRIMARY highlight whenever `selectTab()` changes.
 */
class TabStrip(
    scopeId: String,
    private val tabs: List<String>,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
    private val vertical: Boolean = false,
    private val ownerOverlayId: String? = null,
    private val onTabChanged: (Int) -> Unit,
) : Table(), ThemeAware {

    var activeIndex: Int = 0
        private set

    private val buttons: List<FocusableButton>

    init {
        defaults().pad(if (vertical) 2f else 0f, 0f, if (vertical) 4f else 0f, if (vertical) 0f else 6f)
        buttons = tabs.mapIndexed { idx, label ->
            val btn = FocusableButton(
                focusId = "$scopeId:tab_$idx",
                text = label,
                theme = theme,
                router = router,
                isMobile = isMobile,
                tone = if (idx == 0) ButtonTone.PRIMARY else ButtonTone.NEUTRAL,
                showCaretSlot = vertical,
                ownerOverlayId = ownerOverlayId,
            ) {
                selectTab(idx)
            }
            if (vertical) {
                add(btn).growX().row()
            } else {
                add(btn)
            }
            btn
        }
        applyTheme(theme)
    }

    fun selectTab(index: Int) {
        if (tabs.isEmpty()) return
        val wrapped = ((index % tabs.size) + tabs.size) % tabs.size
        activeIndex = wrapped
        refreshHighlights()
        onTabChanged(activeIndex)
    }

    fun nextTab() = selectTab(activeIndex + 1)
    fun prevTab() = selectTab(activeIndex - 1)

    private fun refreshHighlights() {
        buttons.forEachIndexed { idx, btn ->
            btn.setTone(if (idx == activeIndex) ButtonTone.PRIMARY else ButtonTone.NEUTRAL)
            btn.setText(tabs[idx])
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        refreshHighlights()
        buttons.forEach { it.applyTheme(theme) }
        invalidateHierarchy()
    }
}

/**
 * Floating contextual action menu ("Usar / Dar / Tirar") that captures focus on MODAL layer
 * and restores the exact underlying item focus when dismissed.
 */
class ContextMenu(
    private val menuId: String,
    title: String,
    actions: List<Pair<String, () -> Unit>>,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
) : Table(), ThemeAware {

    private val titleLabel = Label(title, theme.labelStyle(FontRole.CAPTION))
    private val buttons: List<FocusableButton>
    val focusScope: FocusScope

    init {
        pad(12f)
        add(titleLabel).left().padBottom(8f).row()
        buttons = actions.mapIndexed { idx, (label, callback) ->
            val btn = FocusableButton(
                focusId = "$menuId:opt_$idx",
                text = label,
                theme = theme,
                router = router,
                isMobile = isMobile,
            ) {
                close()
                callback()
            }
            add(btn).growX().minWidth(190f).padBottom(5f).row()
            btn
        }
        focusScope = FocusScope(
            scopeId = menuId,
            policy = FocusPolicy.LinearVertical(wrap = true),
            items = buttons,
            defaultFocusId = buttons.firstOrNull()?.focusId,
        )
        pack()
        applyTheme(theme)
    }

    fun openAt(stageX: Float, stageY: Float, stageWidth: Float, stageHeight: Float, onClosed: () -> Unit = {}) {
        pack()
        val clampedX = stageX.coerceIn(8f, (stageWidth - width - 8f).coerceAtLeast(8f))
        val clampedY = stageY.coerceIn(8f, (stageHeight - height - 8f).coerceAtLeast(8f))
        setPosition(clampedX, clampedY)
        isVisible = true
        router.overlayStack.push(
            OverlayNode(
                id = menuId,
                layer = OverlayLayer.MODAL,
                focusScope = focusScope,
                capturesInput = true,
                closeOnCancel = true,
                onClosed = {
                    isVisible = false
                    remove()
                    onClosed()
                },
            ),
        )
    }

    fun close() {
        router.overlayStack.pop(menuId)
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.modalPanelDrawable()
        titleLabel.style = theme.labelStyle(FontRole.CAPTION, theme.palette.textSecondary)
        buttons.forEach { it.applyTheme(theme) }
        invalidateHierarchy()
    }
}

/**
 * PBH-style progressive dialogue box supporting `\p` pages, OptionsTextSpeed, and
 * safe Yes/No or multi-choice prompts that cannot be accidentally skipped while speeding up text.
 */
class DialogueBox(
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
) : Table(), ThemeAware {

    private val speakerLabel = Label("", theme.labelStyle(FontRole.CAPTION))
    private val bodyLabel = Label("", theme.labelStyle(FontRole.DIALOGUE))
    private val promptHintLabel = Label("Continuar [Enter]", theme.labelStyle(FontRole.CAPTION))

    private var pages: List<String> = emptyList()
    private var currentPageIndex: Int = 0
    private var revealedChars: Float = 0f
    private var onFinished: () -> Unit = {}

    val isActive: Boolean
        get() = pages.isNotEmpty()

    init {
        pad(16f)
        bodyLabel.wrap = true
        add(speakerLabel).left().padBottom(6f).row()
        add(bodyLabel).grow().left().top().row()
        add(promptHintLabel).right()
        applyTheme(theme)
    }

    fun startDialogue(speaker: String, rawPbhText: String, onFinished: () -> Unit = {}) {
        this.pages = TextExpander.splitDialoguePages(rawPbhText)
        this.currentPageIndex = 0
        this.revealedChars = 0f
        this.onFinished = onFinished
        speakerLabel.setText(speaker)
        speakerLabel.isVisible = speaker.isNotEmpty()
        bodyLabel.setText("")
        promptHintLabel.isVisible = false
        isVisible = true
    }

    fun update(deltaSeconds: Float, textSpeed: OptionsTextSpeed) {
        if (!isActive) return
        val fullPage = pages[currentPageIndex]
        val charsPerSec = when (textSpeed) {
            OptionsTextSpeed.SLOW -> 26f
            OptionsTextSpeed.MID -> 48f
            OptionsTextSpeed.FAST -> 85f
            OptionsTextSpeed.INSTANT -> Float.MAX_VALUE
        }
        if (charsPerSec == Float.MAX_VALUE) {
            revealedChars = fullPage.length.toFloat()
        } else if (revealedChars < fullPage.length) {
            revealedChars = (revealedChars + charsPerSec * deltaSeconds).coerceAtMost(fullPage.length.toFloat())
        }
        val count = revealedChars.toInt().coerceIn(0, fullPage.length)
        bodyLabel.setText(fullPage.substring(0, count))
        promptHintLabel.isVisible = count >= fullPage.length
    }

    fun onConfirm(): Boolean {
        if (!isActive) return false
        val fullPage = pages[currentPageIndex]
        if (revealedChars.toInt() < fullPage.length) {
            revealedChars = fullPage.length.toFloat()
            bodyLabel.setText(fullPage)
            promptHintLabel.isVisible = true
            return true
        }
        if (currentPageIndex + 1 < pages.size) {
            currentPageIndex++
            revealedChars = 0f
            bodyLabel.setText("")
            promptHintLabel.isVisible = false
            return true
        }
        val done = onFinished
        pages = emptyList()
        isVisible = false
        done()
        return true
    }

    fun createChoiceButtons(
        scopeId: String,
        choices: List<Pair<String, () -> Unit>>,
    ): Pair<Table, FocusScope> {
        val container = Table().apply {
            pad(8f)
            background = theme.modalPanelDrawable()
        }
        val btns = choices.mapIndexed { idx, (label, action) ->
            val btn = FocusableButton(
                focusId = "$scopeId:choice_$idx",
                text = label,
                theme = theme,
                router = router,
                isMobile = isMobile,
                onActivateCallback = action,
            )
            container.add(btn).growX().minWidth(160f).padBottom(4f).row()
            btn
        }
        val scope = FocusScope(scopeId, FocusPolicy.LinearVertical(wrap = true), btns, btns.firstOrNull()?.focusId)
        return container to scope
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.dialogueDrawable()
        speakerLabel.style = theme.labelStyle(FontRole.CAPTION, theme.palette.accentHover)
        bodyLabel.style = theme.labelStyle(FontRole.DIALOGUE, theme.palette.textPrimary)
        promptHintLabel.style = theme.labelStyle(FontRole.CAPTION, theme.palette.focusRing)
        invalidateHierarchy()
    }
}
