package com.pokemno.client.gdx.screens

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.constants.OptionsTextSpeed
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.FocusBoundsHelper
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.input.InputAction
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.settings.SettingsStore
import kotlin.math.sin

data class DialogueChoice(
    val id: String,
    val labelEs: String,
    val enabled: Boolean = true,
    val onSelect: () -> Unit = {},
)

data class DialoguePage(
    val textEs: String,
    val choices: List<DialogueChoice> = emptyList(),
)

data class DialogueScript(
    val pages: List<DialoguePage>,
    val tailXFraction: Float = 0.68f,
)

/**
 * Fase 3 — Pantalla 7: Diálogos (globo de diálogo blanco + cola direccional + cuadro de opciones).
 * Replica fielmente las capturas 9124, 9164, 9172, 9181 y 9187 usando únicamente DesignTokens y ThemeEngine:
 * - Globo blanco superior con esquinas redondeadas, texto oscuro de alto contraste y cola diagonal hacia el hablante.
 * - Triángulo negro de avance en esquina inferior derecha (oculto cuando hay menú de opciones activo).
 * - Cuadro oscuro flotante de opciones (#363B40) con selección plana gris pizarra (#565E66) y navegación teclado/ratón.
 * - Respeta velocidad de texto (OptionsTextSpeed) y reducir movimiento (reduceMotion) desde SettingsStore en vivo.
 */
class DialogueOverlay(
    private val settingsStore: SettingsStore,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean,
) : Group(), ThemeAware {

    val overlayId: String = "dialogue-overlay"

    private var script: DialogueScript? = null
    private var currentPageIndex: Int = 0
    private var revealedChars: Float = 0f
    private var caretTimer: Float = 0f
    private var onClosedCallback: (() -> Unit)? = null

    private val bubbleTable = Table()
    private val textLabel = Label("", theme.labelStyle(FontRole.DIALOGUE, theme.tokens.colors.dialogueBubbleText)).apply {
        wrap = true
        setAlignment(Align.topLeft)
    }
    private val advanceCaret = Image(theme.icons.drawable(UiIcon.CARET_DOWN, theme.tokens.colors.dialogueBubbleText)).apply {
        setScaling(Scaling.none)
    }
    private val tailImage = Image(theme.dialogueTailDrawable()).apply {
        setScaling(Scaling.stretch)
    }
    private val choicePanel = Table().apply { isVisible = false }
    private val choiceRows = mutableListOf<DialogueChoiceRow>()

    private val choiceFocusScope = FocusScope(
        scopeId = "dialogue:choices",
        policy = FocusPolicy.LinearVertical(wrap = true),
    )

    private var topSafeClearanceY: Float = 56f

    init {
        isVisible = false

        // Build white speech bubble shell (9124, 9164-9187)
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        bubbleTable.top().left()
        bubbleTable.pad(sp.xl, sp.xl * 1.4f, sp.lg, sp.xl * 1.2f)
        bubbleTable.add(textLabel).grow().minWidth(0f).top().left().row()
        bubbleTable.add(advanceCaret).size(sz.iconSm, sz.iconSm).bottom().right().padTop(sp.xs)

        // Clicking the bubble skips typewriter or advances to the next dialogue page
        bubbleTable.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                onAdvanceTriggered()
                return true
            }
        })

        addActor(bubbleTable)
        addActor(tailImage)
        addActor(choicePanel)

        applyTheme(theme)
    }

    fun open(
        dialogueScript: DialogueScript,
        topClearance: Float = 56f,
        instantReveal: Boolean = false,
        onClosed: () -> Unit = {},
    ) {
        if (dialogueScript.pages.isEmpty()) return
        script = dialogueScript
        currentPageIndex = 0
        topSafeClearanceY = topClearance
        onClosedCallback = onClosed
        caretTimer = 0f

        showCurrentPage(instantReveal = instantReveal)
        isVisible = true
        toFront()
        layoutOverlay()

        if (!router.overlayStack.contains(overlayId)) {
            router.overlayStack.push(
                OverlayNode(
                    id = overlayId,
                    layer = OverlayLayer.MODAL,
                    focusScope = choiceFocusScope,
                    capturesInput = true,
                    closeOnCancel = false,
                    onAction = { action -> handleDialogueAction(action) },
                    onClosed = {
                        isVisible = false
                        choicePanel.isVisible = false
                        remove()
                        onClosedCallback?.invoke()
                    },
                ),
            )
        }
    }

    fun close() {
        if (router.overlayStack.contains(overlayId)) {
            router.overlayStack.pop(overlayId)
        } else {
            isVisible = false
            choicePanel.isVisible = false
            remove()
        }
    }

    fun tick(deltaSeconds: Float) {
        if (!isVisible) return
        val page = currentPage() ?: return

        if (revealedChars < page.textEs.length) {
            val cps = charsPerSecond()
            if (cps <= 0f || theme.reduceMotion) {
                revealedChars = page.textEs.length.toFloat()
            } else {
                revealedChars = (revealedChars + cps * deltaSeconds).coerceAtMost(page.textEs.length.toFloat())
            }
            updateDisplayedText(page)
            if (revealedChars >= page.textEs.length) {
                onPageTextComplete(page)
            }
        } else if (page.choices.isEmpty()) {
            caretTimer += deltaSeconds
            val bobOffset = if (theme.reduceMotion) 0f else (sin(caretTimer * 5.0) * 2.0).toFloat()
            advanceCaret.translationYCompat(bobOffset)
        }
    }

    fun layoutOverlay(topClearance: Float = topSafeClearanceY) {
        val st = stage ?: return
        topSafeClearanceY = topClearance
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        val maxBubbleW = (st.width - sp.xl * 2f - sz.partyBarWidth - sp.lg).coerceAtLeast(320f)
        val bubbleW = sz.dialogueBubbleWidth.coerceAtMost(maxBubbleW)

        // Wrap text to exact interior width before computing preferred height
        val textCell = bubbleTable.getCell(textLabel)
        textCell?.width(bubbleW - sp.xl * 2.6f)
        bubbleTable.width = bubbleW
        bubbleTable.pack()
        val bubbleH = bubbleTable.height.coerceAtLeast(sz.dialogueBubbleMinHeight)
        bubbleTable.setSize(bubbleW, bubbleH)

        val bubbleX = ((st.width - bubbleW) * 0.5f)
            .coerceIn(sp.lg, (st.width - bubbleW - sz.partyBarWidth - sp.lg).coerceAtLeast(sp.lg))
        val bubbleY = (st.height - topClearance - bubbleH - sp.sm)
            .coerceIn(sp.xl * 2f, (st.height - bubbleH - sp.md).coerceAtLeast(sp.md))
        bubbleTable.setPosition(bubbleX, bubbleY)

        // Anchor diagonal speech tail tucked 2px cleanly under the bubble's bottom border (9124, 9164-9187)
        val tailFrac = (script?.tailXFraction ?: 0.68f).coerceIn(0.22f, 0.82f)
        val tailW = sz.dialogueTailWidth
        val tailH = (sz.dialogueTailHeight).coerceAtMost((bubbleY - sp.xl).coerceAtLeast(36f))
        tailImage.setSize(tailW, tailH)
        tailImage.setPosition(
            (bubbleX + bubbleW * tailFrac - tailW * 0.65f).coerceIn(bubbleX + sp.xl, bubbleX + bubbleW - tailW - sp.xl),
            bubbleY - tailH + 2f,
        )

        // Position dark slate Choice Popup in lower-center when choices are active (9124)
        if (choicePanel.isVisible) {
            choicePanel.pack()
            val choiceX = ((st.width - choicePanel.width) * 0.5f)
                .coerceIn(sp.lg, (st.width - choicePanel.width - sp.lg).coerceAtLeast(sp.lg))
            val maxChoiceY = (bubbleY - choicePanel.height - sp.lg).coerceAtLeast(sp.xl)
            val desiredChoiceY = (st.height * 0.22f).coerceIn(sp.xl, maxChoiceY)
            choicePanel.setPosition(choiceX, desiredChoiceY)
            choicePanel.toFront()
        }
    }

    // --- QA Helper ---
    fun jumpToPageForQa(pageIndex: Int) {
        val pages = script?.pages ?: return
        currentPageIndex = pageIndex.coerceIn(0, pages.lastIndex)
        showCurrentPage(instantReveal = true)
        layoutOverlay()
    }

    private fun currentPage(): DialoguePage? = script?.pages?.getOrNull(currentPageIndex)

    private fun showCurrentPage(instantReveal: Boolean) {
        val page = currentPage() ?: return
        val revealNow = instantReveal || theme.reduceMotion || charsPerSecond() <= 0f
        revealedChars = if (revealNow) page.textEs.length.toFloat() else 0f
        advanceCaret.isVisible = false
        choicePanel.isVisible = false
        choiceRows.clear()
        choiceFocusScope.setItems(emptyList())
        choiceFocusScope.defaultFocusId = null

        updateDisplayedText(page)
        if (revealNow) {
            onPageTextComplete(page)
        }
        layoutOverlay()
    }

    private fun updateDisplayedText(page: DialoguePage) {
        val count = revealedChars.toInt().coerceIn(0, page.textEs.length)
        textLabel.setText(page.textEs.substring(0, count))
    }

    private fun onPageTextComplete(page: DialoguePage) {
        if (page.choices.isEmpty()) {
            advanceCaret.isVisible = true
            choicePanel.isVisible = false
            choiceFocusScope.setItems(emptyList())
            choiceFocusScope.defaultFocusId = null
        } else {
            advanceCaret.isVisible = false
            rebuildChoicePanel(page.choices)
            layoutOverlay()
        }
    }

    private fun rebuildChoicePanel(choices: List<DialogueChoice>) {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        choicePanel.clearChildren()
        choiceRows.clear()
        choicePanel.background = theme.dialogueChoicePanelDrawable()
        choicePanel.pad(sp.sm)

        val rowH = if (isMobile) sz.buttonHeightMobile else sz.dialogueChoiceRowHeight
        choices.forEachIndexed { idx, ch ->
            val row = DialogueChoiceRow(
                focusId = "dialogue:choice:${ch.id}",
                choice = ch,
                initialSelected = idx == 0,
            ) {
                close()
                ch.onSelect()
            }
            choiceRows += row
            choicePanel.add(row)
                .width(sz.dialogueChoiceWidth)
                .height(rowH)
                .padBottom(if (idx < choices.lastIndex) sp.xs else sp.none)
                .row()
        }

        choicePanel.pack()
        choicePanel.isVisible = true
        choiceFocusScope.setItems(choiceRows)
        choiceFocusScope.defaultFocusId = choiceRows.firstOrNull { it.isFocusableEnabled }?.focusId
        if (router.overlayStack.contains(overlayId)) {
            router.navigator.enterScope(choiceFocusScope)
        }
    }

    private fun handleDialogueAction(action: InputAction): Boolean {
        val page = currentPage() ?: return false
        val finished = revealedChars >= page.textEs.length

        return when (action) {
            InputAction.CONFIRM -> {
                if (!finished) {
                    revealedChars = page.textEs.length.toFloat()
                    updateDisplayedText(page)
                    onPageTextComplete(page)
                    true
                } else if (page.choices.isEmpty()) {
                    advanceToNextPageOrClose()
                    true
                } else {
                    // Let FocusNavigator activate the focused choice row
                    false
                }
            }
            InputAction.CANCEL -> {
                if (!finished) {
                    revealedChars = page.textEs.length.toFloat()
                    updateDisplayedText(page)
                    onPageTextComplete(page)
                    true
                } else if (page.choices.isNotEmpty()) {
                    val cancelChoice = page.choices.lastOrNull()
                    close()
                    cancelChoice?.onSelect?.invoke()
                    true
                } else {
                    advanceToNextPageOrClose()
                    true
                }
            }
            else -> false
        }
    }

    private fun onAdvanceTriggered() {
        val page = currentPage() ?: return
        if (revealedChars < page.textEs.length) {
            revealedChars = page.textEs.length.toFloat()
            updateDisplayedText(page)
            onPageTextComplete(page)
        } else if (page.choices.isEmpty()) {
            advanceToNextPageOrClose()
        }
    }

    private fun advanceToNextPageOrClose() {
        val pages = script?.pages ?: return
        if (currentPageIndex < pages.lastIndex) {
            currentPageIndex++
            showCurrentPage(instantReveal = false)
        } else {
            close()
        }
    }

    private fun charsPerSecond(): Float = when (settingsStore.current.account.textSpeed) {
        OptionsTextSpeed.SLOW -> 26f
        OptionsTextSpeed.MID -> 46f
        OptionsTextSpeed.FAST -> 84f
        OptionsTextSpeed.INSTANT -> 0f
    }

    private fun Image.translationYCompat(offsetY: Float) {
        // Subtle 2px vertical cue inside the bubble cell without altering Table layout
        originY = offsetY
    }

    override fun applyTheme(theme: ThemeEngine) {
        val c = theme.tokens.colors
        bubbleTable.background = theme.dialogueBubbleDrawable()
        textLabel.style = theme.labelStyle(FontRole.DIALOGUE, c.dialogueBubbleText)
        advanceCaret.drawable = theme.icons.drawable(UiIcon.CARET_DOWN, c.dialogueBubbleText)
        tailImage.drawable = theme.dialogueTailDrawable()
        choicePanel.background = theme.dialogueChoicePanelDrawable()
        choiceRows.forEach { it.refreshVisuals() }
        layoutOverlay()
    }

    private inner class DialogueChoiceRow(
        override val focusId: String,
        private val choice: DialogueChoice,
        initialSelected: Boolean,
        private val onPick: () -> Unit,
    ) : Table(), Focusable {

        override var isFocusableEnabled: Boolean = choice.enabled
        override var isFocusableVisible: Boolean = true

        private var focused: Boolean = initialSelected
        private var hovered: Boolean = false
        private var pressed: Boolean = false

        private val label = Label(choice.labelEs, theme.labelStyle(FontRole.UI_BODY, theme.tokens.colors.textPrimary)).apply {
            setAlignment(Align.center)
            setEllipsis(true)
        }
        private val stageTmp = Vector2()

        override val focusBounds: FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                !isFocusableEnabled -> UiControlState.DISABLED
                pressed -> UiControlState.PRESSED
                focused -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            pad(sp.xs, sp.md, sp.xs, sp.md)
            center()
            add(label).growX().minWidth(0f).center()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1 && isFocusableEnabled) {
                        hovered = true
                        router.onPointerHover(focusId)
                        refreshVisuals()
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        refreshVisuals()
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    if (!isFocusableEnabled) return false
                    pressed = true
                    refreshVisuals()
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    refreshVisuals()
                    if (wasPressed && isFocusableEnabled && x in 0f..width && y in 0f..height) {
                        onPick()
                    }
                }
            })
            refreshVisuals()
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            refreshVisuals()
        }

        override fun onActivate() {
            if (isFocusableEnabled) {
                onPick()
            }
        }

        fun refreshVisuals() {
            val st = state
            val c = theme.tokens.colors
            background = theme.dialogueChoiceRowDrawable(st)
            label.style = theme.labelStyle(
                FontRole.UI_BODY,
                if (st == UiControlState.DISABLED) c.textDisabled else c.textPrimary,
            )
        }
    }
}
