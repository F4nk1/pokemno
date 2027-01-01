package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode

/**
 * PROVISIONAL confirmation modal built strictly from approved Fase 2 base components
 * (DraggableWindow + UiButton + DesignTokens). Marked provisional until a dedicated
 * confirmation-dialog reference screenshot is provided in Pictures/.
 * Always defaults keyboard/gamepad focus to Cancel when `isDestructive = true`.
 */
class ProvisionalConfirmDialog(
    val dialogId: String,
    title: String,
    message: String,
    confirmLabel: String = "Confirmar",
    cancelLabel: String = "Cancelar",
    private val isDestructive: Boolean = false,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
    private val onConfirm: () -> Unit,
    private val onCancel: () -> Unit = {},
) : Table(), ThemeAware {

    private val window: DraggableWindow
    private val messageLabel: Label
    private val provisionalTag: ThemedLabel
    private val cancelBtn: UiButton
    private val confirmBtn: UiButton
    private val focusScope: FocusScope

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        setFillParent(true)
        background = theme.solidDrawable(c.modalScrim)

        window = DraggableWindow(
            windowId = dialogId,
            title = title,
            theme = theme,
            router = router,
            headerIcon = UiIcon.INFO,
            draggable = true,
            closable = true,
            onCloseRequested = {
                close()
                onCancel()
            },
        )

        messageLabel = Label(message, theme.labelStyle(FontRole.UI_BODY, c.textPrimary)).apply {
            wrap = true
        }
        provisionalTag = ThemedLabel("Diálogo provisional (sin captura de referencia)", FontRole.CAPTION, theme) { it.textMuted }

        cancelBtn = UiButton(
            focusId = "$dialogId:cancel",
            text = cancelLabel,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            isMobile = isMobile,
        ) {
            close()
            onCancel()
        }

        confirmBtn = UiButton(
            focusId = "$dialogId:confirm",
            text = confirmLabel,
            theme = theme,
            router = router,
            variant = if (isDestructive) UiButtonVariant.DANGER else UiButtonVariant.STANDARD,
            isMobile = isMobile,
        ) {
            close()
            onConfirm()
        }

        window.bodyContainer.add(messageLabel).width(sz.confirmDialogWidth - sp.xl * 2f).left().padBottom(sp.sm).row()
        window.bodyContainer.add(provisionalTag).left()

        window.footerContainer.add(cancelBtn).growX().padRight(sp.sm)
        window.footerContainer.add(confirmBtn).growX()

        add(window).width(sz.confirmDialogWidth)

        focusScope = FocusScope(
            scopeId = dialogId,
            policy = FocusPolicy.LinearHorizontal(wrap = true),
            items = listOf(cancelBtn, confirmBtn),
            defaultFocusId = if (isDestructive) cancelBtn.focusId else confirmBtn.focusId,
        )
    }

    fun open(onClosed: () -> Unit = {}) {
        isVisible = true
        toFront()
        router.overlayStack.push(
            OverlayNode(
                id = dialogId,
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
        router.overlayStack.pop(dialogId)
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.solidDrawable(theme.tokens.colors.modalScrim)
        messageLabel.style = theme.labelStyle(FontRole.UI_BODY, theme.tokens.colors.textPrimary)
        provisionalTag.applyTheme(theme)
        window.applyTheme(theme)
    }
}
