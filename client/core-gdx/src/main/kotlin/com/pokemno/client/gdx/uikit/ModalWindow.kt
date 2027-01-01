package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode

/**
 * Hermetic modal dialog container with dimmed scrim, centered panel, and automatic OverlayStack registration.
 * IMPORTANT (Kotlin initialization order): never invokes open `applyTheme()` inside base `init`.
 */
open class ModalWindow(
    val modalId: String,
    title: String,
    protected val theme: ThemeEngine,
    protected val router: InputRouter,
    private val closeOnCancel: Boolean = true,
) : Table(), ThemeAware {

    protected val panel = Table()
    protected val titleLabel = ThemedLabel(title, FontRole.TITLE, theme)
    protected val bodyContainer = Table()
    protected val footerContainer = Table()

    init {
        setFillParent(true)
        panel.pad(18f)
        panel.clip = true
        panel.add(titleLabel).left().padBottom(10f).row()
        panel.add(bodyContainer).grow().padBottom(14f).row()
        panel.add(footerContainer).growX()
        add(panel).minWidth(380f)
        applyBaseModalTheme(theme)
    }

    fun openWithScope(scope: FocusScope, onClosed: () -> Unit = {}) {
        isVisible = true
        router.overlayStack.push(
            OverlayNode(
                id = modalId,
                layer = OverlayLayer.MODAL,
                focusScope = scope,
                capturesInput = true,
                closeOnCancel = closeOnCancel,
                onClosed = {
                    isVisible = false
                    remove()
                    onClosed()
                },
            ),
        )
    }

    fun close() {
        router.overlayStack.pop(modalId)
    }

    private fun applyBaseModalTheme(theme: ThemeEngine) {
        background = theme.solidDrawable(theme.palette.modalScrim)
        panel.background = theme.modalPanelDrawable()
        titleLabel.applyTheme(theme)
    }

    override fun applyTheme(theme: ThemeEngine) {
        applyBaseModalTheme(theme)
        propagateTheme(panel, theme)
        invalidateHierarchy()
    }

    companion object {
        fun propagateTheme(actor: Actor, theme: ThemeEngine) {
            if (actor is ThemeAware) {
                actor.applyTheme(theme)
            }
            if (actor is Group) {
                for (child in actor.children) {
                    propagateTheme(child, theme)
                }
            }
        }
    }
}

/**
 * Confirmation dialog that defaults keyboard/gamepad focus to the SAFE (Cancel) button
 * whenever `isDestructive = true` (e.g. releasing a Pokemon or fleeing from a Shiny).
 */
class ConfirmDialog(
    modalId: String,
    title: String,
    message: String,
    confirmLabel: String = "Confirmar",
    cancelLabel: String = "Cancelar",
    isDestructive: Boolean = false,
    theme: ThemeEngine,
    router: InputRouter,
    isMobile: Boolean = false,
    onConfirm: () -> Unit,
    onCancel: () -> Unit = {},
) : ModalWindow(modalId, title, theme, router, closeOnCancel = true) {

    private val messageLabel = ThemedLabel(message, FontRole.UI_BODY, theme) { it.textSecondary }
    private val cancelBtn: FocusableButton
    private val confirmBtn: FocusableButton
    val focusScope: FocusScope

    init {
        messageLabel.wrap = true
        bodyContainer.add(messageLabel).width(440f).left()

        cancelBtn = FocusableButton(
            focusId = "$modalId:cancel",
            text = cancelLabel,
            theme = theme,
            router = router,
            isMobile = isMobile,
            tone = ButtonTone.NEUTRAL,
        ) {
            close()
            onCancel()
        }

        confirmBtn = FocusableButton(
            focusId = "$modalId:confirm",
            text = confirmLabel,
            theme = theme,
            router = router,
            isMobile = isMobile,
            tone = if (isDestructive) ButtonTone.DANGER else ButtonTone.PRIMARY,
        ) {
            close()
            onConfirm()
        }

        footerContainer.add(cancelBtn).growX().padRight(10f)
        footerContainer.add(confirmBtn).growX()

        focusScope = FocusScope(
            scopeId = modalId,
            policy = FocusPolicy.LinearHorizontal(wrap = true),
            items = listOf(cancelBtn, confirmBtn),
            defaultFocusId = if (isDestructive) cancelBtn.focusId else confirmBtn.focusId,
        )
        applyTheme(theme)
    }

    fun open(onClosed: () -> Unit = {}) {
        openWithScope(focusScope, onClosed)
    }
}
