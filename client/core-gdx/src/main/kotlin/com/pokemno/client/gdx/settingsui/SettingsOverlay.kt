package com.pokemno.client.gdx.settingsui

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.constants.OptionsBattleStyle
import com.pokemno.client.constants.OptionsSound
import com.pokemno.client.constants.OptionsTextSpeed
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.theme.UiTabStyle
import com.pokemno.client.gdx.uikit.DraggableWindow
import com.pokemno.client.gdx.uikit.FocusBoundsHelper
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.uikit.UiTabBar
import com.pokemno.client.gdx.uikit.UiTabItem
import com.pokemno.client.input.ActionMap
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.InputPreset
import com.pokemno.client.input.LogicalKey
import com.pokemno.client.input.MenuRepeatSpeed
import com.pokemno.client.input.PromptGlyphStyle
import com.pokemno.client.input.RunInputMode
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.platform.WindowMode
import com.pokemno.client.settings.AccountSettings
import com.pokemno.client.settings.ColorblindMode
import com.pokemno.client.settings.DeviceSettings
import com.pokemno.client.settings.FontFamilyPreset
import com.pokemno.client.settings.MobileBatteryProfile
import com.pokemno.client.settings.MobileDpadMode
import com.pokemno.client.settings.NameplateVisibility
import com.pokemno.client.settings.RequestPermission
import com.pokemno.client.settings.SettingCategory
import com.pokemno.client.settings.SettingDescriptor
import com.pokemno.client.settings.SettingsRegistry
import com.pokemno.client.settings.SettingsStore
import com.pokemno.client.settings.ThemePreset
import kotlin.math.roundToInt

private sealed interface SettingVisualState {
    data class Toggle(val checked: Boolean) : SettingVisualState
    data class Stepper(val valueLabel: String) : SettingVisualState
    data class Selector(val valueLabel: String) : SettingVisualState
    data class ReadOnly(val valueLabel: String) : SettingVisualState
}

/**
 * 2-column reference-faithful Settings row (9332–9411):
 * - Left cell (~46%): slate-blue flat label cell (#405564 / #283640 border) with white text.
 * - Right cell (~54%): flat utilitarian control matching exact reference grammar:
 *   - Toggle: full-width box with centered green pixel checkmark (#73B921) when ON, blank matte box when OFF.
 *   - Stepper: [-] | Value | [+] horizontal 3-part control.
 *   - Selector: full-width box with centered value + right-aligned SORT_ARROWS icon.
 */
private class SettingFormRow(
    val descriptor: SettingDescriptor,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean,
    private val labelOverride: String? = null,
    private val onStep: (Int) -> Unit,
) : Table(), Focusable, ThemeAware {

    override val focusId: String = "setting:${descriptor.id}"
    override var isFocusableEnabled: Boolean = true
    override var isFocusableVisible: Boolean = true

    private var focused: Boolean = false
    private var hovered: Boolean = false
    private var pressed: Boolean = false

    private val labelCell = Table()
    private val labelWidget = Label(
        "${labelOverride ?: descriptor.labelEs}:",
        theme.labelStyle(FontRole.UI_BODY, theme.tokens.colors.textPrimary),
    ).apply {
        setAlignment(Align.left)
        setEllipsis(true)
    }

    private val controlCell = Table()
    private var visualState: SettingVisualState = SettingVisualState.Selector("")
    private val stageTmp = Vector2()

    override val focusBounds: FocusRect
        get() = FocusBoundsHelper.compute(this, stageTmp)

    private val controlVisualState: UiControlState
        get() = when {
            !isFocusableEnabled -> UiControlState.DISABLED
            pressed -> UiControlState.PRESSED
            focused -> UiControlState.SELECTED
            hovered -> UiControlState.HOVER
            else -> UiControlState.NORMAL
        }

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val rowH = if (isMobile) sz.buttonHeightMobile else sz.settingsRowHeight

        labelCell.pad(sp.xxs, sp.md, sp.xxs, sp.md)
        labelCell.left()
        labelCell.add(labelWidget).growX().minWidth(0f).left()

        add(labelCell).width(228f).height(rowH).padRight(sp.md)
        add(controlCell).growX().minWidth(0f).prefWidth(0f).height(rowH)

        applyTheme(theme)
    }

    fun updateLabelColumnWidth(labelColW: Float) {
        getCell(labelCell)?.width(labelColW)
    }

    fun bindState(state: SettingVisualState) {
        visualState = state
        isFocusableEnabled = state !is SettingVisualState.ReadOnly
        rebuildControl()
    }

    fun setFocusedPreview(isFocused: Boolean) {
        focused = isFocused
        rebuildControl()
    }

    override fun onFocusChanged(focused: Boolean) {
        this.focused = focused
        rebuildControl()
    }

    override fun onActivate() {
        if (isFocusableEnabled) {
            onStep(+1)
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        val c = theme.tokens.colors
        labelCell.background = theme.labelCellDrawable()
        labelWidget.style = theme.labelStyle(
            FontRole.UI_BODY,
            if (isFocusableEnabled) c.textPrimary else c.textDisabled,
        )
        rebuildControl()
        invalidateHierarchy()
    }

    private fun rebuildControl() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors
        val st = controlVisualState

        controlCell.clearChildren()
        controlCell.clearListeners()

        when (val vs = visualState) {
            is SettingVisualState.Toggle -> {
                val box = Table().apply {
                    background = theme.settingControlDrawable(st, offState = !vs.checked)
                    center()
                    if (vs.checked) {
                        add(Image(theme.icons.drawable(UiIcon.CHECKMARK, c.checkGreen)).apply {
                            setScaling(Scaling.none)
                        }).size(sz.iconSm, sz.iconSm)
                    }
                }
                attachPointerHandlers(box, stepDir = +1)
                controlCell.add(box).grow()
            }

            is SettingVisualState.Stepper -> {
                val minusBox = Table().apply {
                    background = theme.settingControlDrawable(if (focused) UiControlState.SELECTED else UiControlState.NORMAL)
                    center()
                    add(Label("-", theme.labelStyle(FontRole.UI_BODY, c.textPrimary)))
                }
                val valueBox = Table().apply {
                    background = theme.settingControlDrawable(st)
                    center().pad(sp.none, sp.sm, sp.none, sp.sm)
                    add(Label(vs.valueLabel, theme.labelStyle(FontRole.STATS_MONO, c.textPrimary)).apply {
                        setAlignment(Align.center)
                        setEllipsis(true)
                    }).growX().minWidth(0f)
                }
                val plusBox = Table().apply {
                    background = theme.settingControlDrawable(if (focused) UiControlState.SELECTED else UiControlState.NORMAL)
                    center()
                    add(Label("+", theme.labelStyle(FontRole.UI_BODY, c.textPrimary)))
                }
                attachPointerHandlers(minusBox, stepDir = -1)
                attachPointerHandlers(valueBox, stepDir = +1)
                attachPointerHandlers(plusBox, stepDir = +1)

                controlCell.add(minusBox).width(sz.settingsStepperBtnWidth).growY().padRight(sp.xxs)
                controlCell.add(valueBox).grow().minWidth(0f).prefWidth(0f).padRight(sp.xxs)
                controlCell.add(plusBox).width(sz.settingsStepperBtnWidth).growY()
            }

            is SettingVisualState.Selector -> {
                val box = Table().apply {
                    background = theme.settingControlDrawable(st)
                    pad(sp.none, sp.md, sp.none, sp.sm)
                    add().width(sz.iconSm)
                    add(Label(vs.valueLabel, theme.labelStyle(FontRole.UI_BODY, c.textPrimary)).apply {
                        setAlignment(Align.center)
                        setEllipsis(true)
                    }).growX().minWidth(0f)
                    add(Image(theme.icons.drawable(UiIcon.SORT_ARROWS, c.iconTintDefault)).apply {
                        setScaling(Scaling.fit)
                    }).size(sz.iconSm, sz.iconSm).right()
                }
                attachPointerHandlers(box, stepDir = +1)
                controlCell.add(box).grow()
            }

            is SettingVisualState.ReadOnly -> {
                val box = Table().apply {
                    background = theme.settingControlDrawable(UiControlState.DISABLED)
                    pad(sp.none, sp.md, sp.none, sp.md)
                    add(Label(vs.valueLabel, theme.labelStyle(FontRole.STATS_MONO, c.textDisabled)).apply {
                        setAlignment(Align.center)
                        setEllipsis(true)
                    }).growX().minWidth(0f)
                }
                controlCell.add(box).grow()
            }
        }
    }

    private fun attachPointerHandlers(target: Table, stepDir: Int) {
        target.addListener(object : InputListener() {
            override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1 && isFocusableEnabled) {
                    hovered = true
                    router.onPointerHover(focusId)
                    rebuildControl()
                }
            }

            override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1) {
                    hovered = false
                    pressed = false
                    rebuildControl()
                }
            }

            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                if (!isFocusableEnabled) return false
                pressed = true
                router.onPointerHover(focusId)
                rebuildControl()
                return true
            }

            override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                val wasPressed = pressed
                pressed = false
                rebuildControl()
                if (wasPressed && isFocusableEnabled && x in 0f..target.width && y in 0f..target.height) {
                    onStep(stepDir)
                }
            }
        })
    }
}

/**
 * Fase 3 — Pantalla 6: Configuración (Ajustes).
 * Migrada por completo al sistema de diseño de Fase 2 (DraggableWindow + UiTabBar SIDEBAR_VERTICAL + UiButton),
 * replicando fielmente las capturas 9332, 9354, 9370, 9376, 9381, 9390, 9396, 9403 y 9411:
 * - Ventana arrastrable con barra de título #3E505E ("Ajustes") y botón de cierre ×.
 * - Barra lateral vertical izquierda sobre #3A3F42 con barra blanca activa de 3px (#FDFDFD).
 * - Formulario de 2 columnas (etiqueta azul pizarra #405564 + checkbox con check verde, stepper -/v/+ o selector ↕).
 * - Pie con Restablecer pestaña a la izquierda y Cancelar (revierte cambios no guardados) / Guardar a la derecha.
 * - 100% conectado en vivo a SettingsStore (tipografía, tema, escalado, audio, controles, combate, accesibilidad).
 */
class SettingsOverlay(
    private val settingsStore: SettingsStore,
    private val platformBridge: PlatformBridge,
    theme: ThemeEngine,
    router: InputRouter,
    private val onToast: (String) -> Unit,
) : DraggableWindow(
    windowId = "settings-overlay",
    title = "Ajustes",
    theme = theme,
    router = router,
    draggable = true,
    closable = true,
    onCloseRequested = null,
) {
    val modalId: String = "settings-overlay"

    private val isMobile = platformBridge.deviceProfile.isMobile
    private val categories = SettingCategory.entries.toList()
    private var activeCategory: SettingCategory = SettingCategory.INTERFACE_AND_TYPOGRAPHY

    private var savedAccountSnapshot: AccountSettings? = null
    private var savedDeviceSnapshot: DeviceSettings? = null
    private var qaLongLabelOverride: Boolean = false
    private var qaForcePendingBanner: Boolean = false

    private val sidebarTabs: UiTabBar
    private val rowsTable = Table()
    private val scrollPane: ScrollPane
    private val pendingDisplayBanner = ThemedLabel("", FontRole.CAPTION, theme) { it.danger }.apply {
        wrap = true
        isVisible = false
    }
    private val descriptionLabel = ThemedLabel("", FontRole.CAPTION, theme) { it.textSecondary }.apply {
        setEllipsis(true)
    }

    private val resetCategoryBtn: UiButton
    private val cancelBtn: UiButton
    private val saveBtn: UiButton

    private val rowWidgets = mutableListOf<SettingFormRow>()
    private val focusScope = FocusScope(
        scopeId = "settings-rows",
        policy = FocusPolicy.LinearVertical(wrap = true),
        onEnsureVisible = { id -> scrollToRow(id) },
    )

    private var onClosedCallback: (() -> Unit)? = null

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        val tabItems = categories.map { cat ->
            UiTabItem(id = cat.name.lowercase(), label = shortTabTitle(cat))
        }
        sidebarTabs = UiTabBar(
            tabStyle = UiTabStyle.SIDEBAR_VERTICAL,
            items = tabItems,
            theme = theme,
            initialIndex = 0,
        ) { idx, _ ->
            activeCategory = categories[idx]
            rebuildCategoryRows()
            scrollPane.scrollY = 0f
        }

        rowsTable.top().left()
        scrollPane = ScrollPane(rowsTable, theme.scrollPaneStyle()).apply {
            setFadeScrollBars(false)
            setOverscroll(false, false)
            setScrollingDisabled(true, false)
        }

        val rightCol = Table().apply {
            top().left()
            add(pendingDisplayBanner).growX().minWidth(0f).left().padBottom(sp.xs).row()
            add(scrollPane).grow().minWidth(0f).prefWidth(0f).padBottom(sp.xs).row()
            add(descriptionLabel).growX().minWidth(0f).left()
        }

        bodyContainer.clearChildren()
        bodyContainer.pad(sp.lg, sp.md, sp.sm, sp.md)
        bodyContainer.add(sidebarTabs).width(sz.settingsSidebarWidth).top().left().padRight(sp.md)
        bodyContainer.add(rightCol).grow().minWidth(0f).prefWidth(0f)

        resetCategoryBtn = UiButton(
            focusId = "settings:reset-cat",
            text = "Restablecer pestaña",
            theme = theme,
            router = router,
            variant = UiButtonVariant.DANGER,
            fontRole = FontRole.CAPTION,
            isMobile = isMobile,
        ) {
            settingsStore.resetCategory(activeCategory)
            refreshRowStates()
            onToast("Pestaña «${shortTabTitle(activeCategory)}» restablecida")
        }

        cancelBtn = UiButton(
            focusId = "settings:cancel",
            text = "Cancelar",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.UI_BODY,
            isMobile = isMobile,
        ) {
            cancelAndClose()
        }

        saveBtn = UiButton(
            focusId = "settings:save",
            text = "Guardar",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.UI_BODY,
            isMobile = isMobile,
        ) {
            saveAndClose()
        }

        footerContainer.clearChildren()
        footerContainer.pad(sp.xs, sp.lg, sp.md, sp.lg)
        footerContainer.add(resetCategoryBtn).left()
        footerContainer.add().expandX()
        footerContainer.add(cancelBtn).right().padRight(sp.sm)
        footerContainer.add(saveBtn).right()

        wireHeaderCloseButton()
        isVisible = false
        rebuildCategoryRows()
        applyTheme(theme)
    }

    private fun wireHeaderCloseButton() {
        headerBar.children.forEach { child ->
            if (child is UiButton && child.focusId == "$windowId:close") {
                child.clearListeners()
                child.addListener(object : InputListener() {
                    override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean = true
                    override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                        if (x in 0f..child.width && y in 0f..child.height) {
                            cancelAndClose()
                        }
                    }
                })
            }
        }
    }

    fun open(onClosed: () -> Unit = {}) {
        onClosedCallback = onClosed
        savedAccountSnapshot = settingsStore.current.account
        savedDeviceSnapshot = settingsStore.current.device
        qaLongLabelOverride = false
        qaForcePendingBanner = false

        rebuildCategoryRows()
        updateResponsiveSize(centerOnStage = true)
        isVisible = true
        toFront()

        if (!router.overlayStack.contains(modalId)) {
            router.overlayStack.push(
                OverlayNode(
                    id = modalId,
                    layer = OverlayLayer.MODAL,
                    focusScope = focusScope,
                    capturesInput = true,
                    closeOnCancel = false,
                    onAction = { action -> handleOverlayAction(action) },
                    onClosed = {
                        isVisible = false
                        remove()
                        onClosedCallback?.invoke()
                    },
                ),
            )
        }
    }

    fun close() {
        if (router.overlayStack.contains(modalId)) {
            router.overlayStack.pop(modalId)
        } else {
            isVisible = false
            remove()
        }
    }

    private fun saveAndClose() {
        settingsStore.confirmPendingDisplayChange()
        settingsStore.flush()
        savedAccountSnapshot = null
        savedDeviceSnapshot = null
        onToast("Ajustes guardados")
        close()
    }

    private fun cancelAndClose() {
        if (settingsStore.pendingDisplayConfirmation.value != null) {
            settingsStore.revertPendingDisplayChange()
        }
        val accSnap = savedAccountSnapshot
        val devSnap = savedDeviceSnapshot
        if (accSnap != null && devSnap != null) {
            val changed = (accSnap != settingsStore.current.account || devSnap != settingsStore.current.device)
            if (changed) {
                settingsStore.updateAccount { accSnap }
                settingsStore.updateDevice { devSnap }
                onToast("Cambios de ajustes descartados")
            }
        }
        savedAccountSnapshot = null
        savedDeviceSnapshot = null
        close()
    }

    fun updateResponsiveSize(centerOnStage: Boolean = false) {
        val st = stage ?: return
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val maxW = (st.width - sp.xl * 2f).coerceAtLeast(sz.settingsWindowMinWidth.coerceAtMost(st.width - sp.md))
        val maxH = (st.height - sp.xl * 2f).coerceAtLeast(sz.settingsWindowMinHeight.coerceAtMost(st.height - sp.md))
        val targetW = sz.settingsWindowWidth.coerceAtMost(maxW)
        val targetH = sz.settingsWindowHeight.coerceAtMost(maxH)
        setSize(targetW, targetH)

        // Keep label column ~45% of right pane cleanly across 960x540, 1280x720, and 1920x1080
        val rightPaneW = (targetW - sz.settingsSidebarWidth - sp.md * 4f - sz.scrollbarWidth).coerceAtLeast(240f)
        val labelColW = (rightPaneW * 0.46f).coerceIn(140f, 250f)
        rowWidgets.forEach { it.updateLabelColumnWidth(labelColW) }

        if (centerOnStage) {
            setPositionClamped((st.width - width) * 0.5f, (st.height - height) * 0.5f)
        } else {
            clampToStage()
        }
    }

    fun updatePendingBanner() {
        val pending = settingsStore.pendingDisplayConfirmation.value
        if (pending != null) {
            pendingDisplayBanner.isVisible = true
            pendingDisplayBanner.setText(
                "Cambio de pantalla pendiente: revierte en ${pending.remainingSeconds.roundToInt()} s (Enter confirma, Esc revierte)",
            )
        } else if (!qaForcePendingBanner) {
            pendingDisplayBanner.isVisible = false
        }
    }

    // --- QA Hooks (used strictly by --capture-dir verification shots) ---

    fun selectCategoryForQa(category: SettingCategory, focusRowIndex: Int = 0, longLabel: Boolean = false) {
        qaLongLabelOverride = longLabel
        qaForcePendingBanner = longLabel
        val idx = categories.indexOf(category).coerceAtLeast(0)
        sidebarTabs.selectTab(idx)
        updateResponsiveSize(centerOnStage = true)
        rowWidgets.forEach { it.setFocusedPreview(false) }
        rowWidgets.getOrNull(focusRowIndex)?.setFocusedPreview(true)
        if (longLabel) {
            pendingDisplayBanner.isVisible = true
            pendingDisplayBanner.setText("Cambio de pantalla pendiente: revierte en 12 s (Enter confirma, Esc revierte)")
        }
        updateDescriptionForIndex(focusRowIndex)
    }

    private fun handleOverlayAction(action: InputAction): Boolean {
        val pending = settingsStore.pendingDisplayConfirmation.value
        if (pending != null) {
            if (action == InputAction.CONFIRM) {
                settingsStore.confirmPendingDisplayChange()
                onToast("Modo de pantalla confirmado")
                return true
            }
            if (action == InputAction.CANCEL) {
                settingsStore.revertPendingDisplayChange()
                refreshRowStates()
                onToast("Modo de pantalla revertido")
                return true
            }
        }

        return when (action) {
            InputAction.CANCEL -> {
                cancelAndClose()
                true
            }
            InputAction.TAB_NEXT -> {
                sidebarTabs.nextTab()
                true
            }
            InputAction.TAB_PREV -> {
                sidebarTabs.prevTab()
                true
            }
            InputAction.NAV_LEFT -> {
                val desc = focusedDescriptor() ?: return false
                stepSetting(desc, -1)
                true
            }
            InputAction.NAV_RIGHT -> {
                val desc = focusedDescriptor() ?: return false
                stepSetting(desc, +1)
                true
            }
            else -> false
        }
    }

    private fun focusedDescriptor(): SettingDescriptor? {
        val fid = focusScope.focusedId ?: return null
        return rowWidgets.firstOrNull { it.focusId == fid }?.descriptor
    }

    private fun rebuildCategoryRows() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        rowsTable.clearChildren()
        rowWidgets.clear()

        val descriptors = SettingsRegistry.forCategory(activeCategory, platformBridge.deviceProfile.platform)
        descriptors.forEachIndexed { idx, desc ->
            val longOverride = if (qaLongLabelOverride && idx == 0) {
                "${desc.labelEs} (Configuración extendida de alta precisión)"
            } else {
                null
            }
            val row = SettingFormRow(
                descriptor = desc,
                theme = theme,
                router = router,
                isMobile = isMobile,
                labelOverride = longOverride,
            ) { dir ->
                stepSetting(desc, dir)
            }
            row.bindState(visualStateFor(desc))
            rowWidgets += row
            rowsTable.add(row).growX().minWidth(0f).prefWidth(0f).padBottom(sp.sm).row()
        }

        // Reference 9390: In Controls tab, display the active ActionMap keybindings cleanly below the controls options
        if (activeCategory == SettingCategory.CONTROLS_AND_INPUT) {
            rowsTable.add(ThemedLabel("Teclas asignadas actualmente", FontRole.CAPTION, theme) { it.textMuted })
                .left().padTop(sp.sm).padBottom(sp.xs).row()

            val bindings = settingsStore.current.account.actionMap.bindings
            val displayActions = listOf(
                InputAction.CONFIRM to "Tecla A (Confirmar)",
                InputAction.CANCEL to "Tecla B (Cancelar)",
                InputAction.RUN to "Tecla Correr",
                InputAction.MENU to "Tecla Menú / Ajustes",
                InputAction.NAV_UP to "Tecla Arriba",
                InputAction.NAV_DOWN to "Tecla Abajo",
                InputAction.NAV_LEFT to "Tecla Izquierda",
                InputAction.NAV_RIGHT to "Tecla Derecha",
                InputAction.TAB_PREV to "Pestaña anterior",
                InputAction.TAB_NEXT to "Pestaña siguiente",
            )
            for ((act, labelEs) in displayActions) {
                val keysText = bindings[act]?.keys?.joinToString(" / ") { formatLogicalKey(it) }
                    ?.takeIf { it.isNotEmpty() } ?: "Sin asignar"
                val keyRow = Table()
                val kLabel = Table().apply {
                    background = theme.labelCellDrawable()
                    pad(sp.xxs, sp.md, sp.xxs, sp.md)
                    left()
                    add(Label("$labelEs:", theme.labelStyle(FontRole.UI_BODY, theme.tokens.colors.textPrimary)).apply {
                        setEllipsis(true)
                    }).growX().minWidth(0f).left()
                }
                val kVal = Table().apply {
                    background = theme.settingControlDrawable(UiControlState.NORMAL)
                    center()
                    add(Label(keysText, theme.labelStyle(FontRole.STATS_MONO, theme.tokens.colors.textPrimary)).apply {
                        setAlignment(Align.center)
                        setEllipsis(true)
                    }).growX().minWidth(0f)
                }
                keyRow.add(kLabel).width(228f).height(sz.settingsRowHeight).padRight(sp.md)
                keyRow.add(kVal).growX().minWidth(0f).prefWidth(0f).height(sz.settingsRowHeight)
                rowsTable.add(keyRow).growX().minWidth(0f).prefWidth(0f).padBottom(sp.sm).row()
            }
        }

        val allFocusables: List<Focusable> = rowWidgets.filter { it.isFocusableEnabled } +
            listOf(resetCategoryBtn, cancelBtn, saveBtn)
        focusScope.setItems(allFocusables)
        focusScope.defaultFocusId = allFocusables.firstOrNull()?.focusId
        if (router.overlayStack.contains(modalId)) {
            router.navigator.enterScope(focusScope)
        }
        updateDescriptionForCurrentFocus()
        rowsTable.invalidateHierarchy()
    }

    private fun refreshRowStates() {
        for (row in rowWidgets) {
            row.bindState(visualStateFor(row.descriptor))
        }
        if (activeCategory == SettingCategory.CONTROLS_AND_INPUT) {
            rebuildCategoryRows()
            updateResponsiveSize(centerOnStage = false)
        }
        updateDescriptionForCurrentFocus()
    }

    private fun updateDescriptionForCurrentFocus() {
        val desc = focusedDescriptor()
        descriptionLabel.setText(desc?.descriptionEs ?: "Categoría: ${activeCategory.displayTitleEs}")
    }

    private fun updateDescriptionForIndex(idx: Int) {
        val desc = rowWidgets.getOrNull(idx)?.descriptor
        descriptionLabel.setText(desc?.descriptionEs ?: "Categoría: ${activeCategory.displayTitleEs}")
    }

    private fun scrollToRow(focusId: String) {
        updateDescriptionForCurrentFocus()
        val target = rowWidgets.firstOrNull { it.focusId == focusId } ?: return
        rowsTable.validate()
        scrollPane.validate()
        val coords = target.localToActorCoordinates(scrollPane.actor, Vector2(0f, 0f))
        scrollPane.scrollTo(coords.x, coords.y, target.width, target.height, false, true)
    }

    private fun stepSetting(desc: SettingDescriptor, dir: Int) {
        val s = settingsStore.current
        when (desc.id) {
            "ui.fontFamily" -> settingsStore.updateAccount { it.copy(fontFamily = cycleEnum(it.fontFamily, dir)) }
            "ui.scale" -> settingsStore.updateDevice { it.copy(uiScale = (it.uiScale + dir * 0.10f).coerceIn(0.80f, 1.60f)) }
            "ui.fontScale" -> settingsStore.updateAccount { it.copy(uiFontScale = (it.uiFontScale + dir * 0.10f).coerceIn(0.80f, 1.60f)) }
            "ui.dialogueFontScale" -> settingsStore.updateAccount { it.copy(dialogueFontScale = (it.dialogueFontScale + dir * 0.10f).coerceIn(0.80f, 1.60f)) }
            "ui.chatFontScale" -> settingsStore.updateAccount { it.copy(chatFontScale = (it.chatFontScale + dir * 0.10f).coerceIn(0.80f, 1.60f)) }
            "ui.theme" -> settingsStore.updateAccount { it.copy(theme = cycleEnum(it.theme, dir)) }
            "ui.windowFrameType" -> settingsStore.updateAccount { it.copy(windowFrameType = (it.windowFrameType + dir + 20) % 20) }
            "ui.hudEditor" -> {
                settingsStore.updateDevice {
                    val nextOpacity = if (it.mobileHudLayout.dpadOpacity > 0.85f) 0.45f else it.mobileHudLayout.dpadOpacity + 0.15f
                    it.copy(mobileHudLayout = it.mobileHudLayout.copy(dpadOpacity = nextOpacity))
                }
                onToast("Opacidad HUD móvil ajustada en vivo")
            }

            "display.windowMode" -> settingsStore.beginPendingDisplayChange { it.copy(windowMode = cycleEnum(it.windowMode, dir)) }
            "display.vsync" -> settingsStore.updateDevice { it.copy(vSync = !it.vSync) }
            "display.fpsLimit" -> {
                val options = listOf(30, 60, 120, 0)
                val idx = options.indexOf(s.device.fpsLimit).let { if (it < 0) 1 else it }
                val next = options[(idx + dir + options.size) % options.size]
                settingsStore.updateDevice { it.copy(fpsLimit = next) }
            }
            "display.mobileBatteryProfile" -> settingsStore.updateDevice { it.copy(mobileBatteryProfile = cycleEnum(it.mobileBatteryProfile, dir)) }
            "display.keepScreenOn" -> settingsStore.updateDevice { it.copy(keepScreenOn = !it.keepScreenOn) }
            "display.worldIntegerZoom" -> settingsStore.updateDevice { it.copy(worldIntegerZoom = (it.worldIntegerZoom + dir + 5) % 5) }
            "display.maxVisiblePlayers" -> settingsStore.updateDevice { it.copy(maxVisiblePlayers = (it.maxVisiblePlayers + dir * 10).coerceIn(10, 150)) }
            "display.showOtherFollowers" -> settingsStore.updateDevice { it.copy(showOtherFollowers = !it.showOtherFollowers) }
            "display.nameplates" -> settingsStore.updateDevice { it.copy(nameplates = cycleEnum(it.nameplates, dir)) }

            "audio.master" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(masterVolume = (it.audio.masterVolume + dir * 0.10f).coerceIn(0f, 1f))) }
            "audio.bgm" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(bgmVolume = (it.audio.bgmVolume + dir * 0.10f).coerceIn(0f, 1f))) }
            "audio.sfx" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(sfxVolume = (it.audio.sfxVolume + dir * 0.10f).coerceIn(0f, 1f))) }
            "audio.cries" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(criesVolume = (it.audio.criesVolume + dir * 0.10f).coerceIn(0f, 1f))) }
            "audio.ui" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(uiVolume = (it.audio.uiVolume + dir * 0.10f).coerceIn(0f, 1f))) }
            "audio.mmoAlerts" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(mmoAlertsVolume = (it.audio.mmoAlertsVolume + dir * 0.10f).coerceIn(0f, 1f))) }
            "audio.muteWhenUnfocused" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(muteWhenUnfocused = !it.audio.muteWhenUnfocused)) }
            "audio.output" -> settingsStore.updateDevice { it.copy(audio = it.audio.copy(soundOutput = cycleEnum(it.audio.soundOutput, dir))) }

            "controls.preset" -> settingsStore.updateAccount {
                val nextPreset = cycleEnum(it.inputPreset, dir)
                it.copy(inputPreset = nextPreset, actionMap = ActionMap.fromPreset(nextPreset))
            }
            "controls.runMode" -> settingsStore.updateAccount { it.copy(runInputMode = cycleEnum(it.runInputMode, dir)) }
            "controls.repeatSpeed" -> settingsStore.updateAccount { it.copy(menuRepeatSpeed = cycleEnum(it.menuRepeatSpeed, dir)) }
            "controls.promptGlyphs" -> settingsStore.updateDevice { it.copy(promptGlyphStyle = cycleEnum(it.promptGlyphStyle, dir)) }
            "controls.mobileDpadMode" -> settingsStore.updateDevice {
                it.copy(mobileHudLayout = it.mobileHudLayout.copy(dpadMode = cycleEnum(it.mobileHudLayout.dpadMode, dir)))
            }
            "controls.mobileLeftHanded" -> settingsStore.updateDevice {
                it.copy(mobileHudLayout = it.mobileHudLayout.copy(leftHanded = !it.mobileHudLayout.leftHanded))
            }
            "controls.haptics" -> settingsStore.updateDevice { it.copy(hapticsEnabled = !it.hapticsEnabled) }

            "gameplay.textSpeed" -> settingsStore.updateAccount { it.copy(textSpeed = cycleEnum(it.textSpeed, dir)) }
            "gameplay.battleAnimations" -> settingsStore.updateAccount { it.copy(battleAnimationsEnabled = !it.battleAnimationsEnabled) }
            "gameplay.battleStyle" -> settingsStore.updateAccount { it.copy(battleStyle = cycleEnum(it.battleStyle, dir)) }
            "gameplay.confirmFleeShiny" -> settingsStore.updateAccount {
                it.copy(safetyConfirmations = it.safetyConfirmations.copy(confirmFleeShiny = !it.safetyConfirmations.confirmFleeShiny))
            }
            "gameplay.rememberBattleCursor" -> settingsStore.updateAccount { it.copy(rememberLastBattleCursor = !it.rememberLastBattleCursor) }

            "social.chatOpacity" -> settingsStore.updateAccount {
                it.copy(chat = it.chat.copy(backgroundOpacity = (it.chat.backgroundOpacity + dir * 0.10f).coerceIn(0.20f, 1.0f)))
            }
            "social.duelRequests" -> settingsStore.updateAccount { it.copy(privacy = it.privacy.copy(duelRequests = cycleEnum(it.privacy.duelRequests, dir))) }
            "social.tradeRequests" -> settingsStore.updateAccount { it.copy(privacy = it.privacy.copy(tradeRequests = cycleEnum(it.privacy.tradeRequests, dir))) }
            "social.streamerMode" -> settingsStore.updateAccount { it.copy(privacy = it.privacy.copy(streamerMode = !it.privacy.streamerMode)) }

            "accessibility.colorblindMode" -> settingsStore.updateAccount { it.copy(colorblindMode = cycleEnum(it.colorblindMode, dir)) }
            "accessibility.reduceMotion" -> settingsStore.updateAccount { it.copy(reduceMotion = !it.reduceMotion) }
            "accessibility.highContrastFocus" -> settingsStore.updateAccount { it.copy(highContrastFocus = !it.highContrastFocus) }
            "accessibility.singleTapHoldAssist" -> settingsStore.updateAccount {
                val next = !it.singleTapHoldAssist
                it.copy(singleTapHoldAssist = next, runInputMode = if (next) RunInputMode.TOGGLE else it.runInputMode)
            }
        }
        refreshRowStates()
    }

    private fun visualStateFor(desc: SettingDescriptor): SettingVisualState {
        val s = settingsStore.current
        return when (desc.id) {
            "ui.fontFamily" -> SettingVisualState.Selector(
                when (s.account.fontFamily) {
                    FontFamilyPreset.PIXEL_CLASSIC -> "Pixel clásica"
                    FontFamilyPreset.CLEAN_SANS -> "Sans limpia"
                    FontFamilyPreset.HIGH_LEGIBILITY -> "Alta legibilidad"
                },
            )
            "ui.scale" -> SettingVisualState.Stepper(String.format("%.1fx", s.device.uiScale))
            "ui.fontScale" -> SettingVisualState.Stepper(pct(s.account.uiFontScale))
            "ui.dialogueFontScale" -> SettingVisualState.Stepper(pct(s.account.dialogueFontScale))
            "ui.chatFontScale" -> SettingVisualState.Stepper(pct(s.account.chatFontScale))
            "ui.theme" -> SettingVisualState.Selector(
                when (s.account.theme) {
                    ThemePreset.DARK -> "Oscuro"
                    ThemePreset.LIGHT -> "Claro"
                    ThemePreset.EMERALD_CLASSIC -> "Esmeralda"
                    ThemePreset.HIGH_CONTRAST -> "Alto contraste"
                },
            )
            "ui.windowFrameType" -> SettingVisualState.Stepper("Marco #${s.account.windowFrameType + 1} / 20")
            "ui.hudEditor" -> SettingVisualState.Stepper(pct(s.device.mobileHudLayout.dpadOpacity))

            "display.windowMode" -> SettingVisualState.Selector(
                when (s.device.windowMode) {
                    WindowMode.WINDOWED -> "Ventana"
                    WindowMode.BORDERLESS -> "Sin bordes"
                    WindowMode.FULLSCREEN -> "Pantalla completa"
                },
            )
            "display.vsync" -> SettingVisualState.Toggle(s.device.vSync)
            "display.fpsLimit" -> SettingVisualState.Stepper(if (s.device.fpsLimit == 0) "Sin límite" else "${s.device.fpsLimit} FPS")
            "display.mobileBatteryProfile" -> SettingVisualState.Selector(
                when (s.device.mobileBatteryProfile) {
                    MobileBatteryProfile.BATTERY_SAVER_30 -> "Ahorro (30 FPS)"
                    MobileBatteryProfile.FLUID_60 -> "Fluido (60 FPS)"
                },
            )
            "display.keepScreenOn" -> SettingVisualState.Toggle(s.device.keepScreenOn)
            "display.worldIntegerZoom" -> SettingVisualState.Stepper(if (s.device.worldIntegerZoom == 0) "Automático" else "${s.device.worldIntegerZoom}x")
            "display.maxVisiblePlayers" -> SettingVisualState.Stepper("${s.device.maxVisiblePlayers}")
            "display.showOtherFollowers" -> SettingVisualState.Toggle(s.device.showOtherFollowers)
            "display.nameplates" -> SettingVisualState.Selector(
                when (s.device.nameplates) {
                    NameplateVisibility.ALL -> "Todos"
                    NameplateVisibility.FRIENDS_ONLY -> "Solo amigos"
                    NameplateVisibility.NONE -> "Ninguno"
                },
            )

            "audio.master" -> SettingVisualState.Stepper(pct(s.device.audio.masterVolume))
            "audio.bgm" -> SettingVisualState.Stepper(pct(s.device.audio.bgmVolume))
            "audio.sfx" -> SettingVisualState.Stepper(pct(s.device.audio.sfxVolume))
            "audio.cries" -> SettingVisualState.Stepper(pct(s.device.audio.criesVolume))
            "audio.ui" -> SettingVisualState.Stepper(pct(s.device.audio.uiVolume))
            "audio.mmoAlerts" -> SettingVisualState.Stepper(pct(s.device.audio.mmoAlertsVolume))
            "audio.muteWhenUnfocused" -> SettingVisualState.Toggle(s.device.audio.muteWhenUnfocused)
            "audio.output" -> SettingVisualState.Selector(if (s.device.audio.soundOutput == OptionsSound.STEREO) "Estéreo" else "Mono")

            "controls.preset" -> SettingVisualState.Selector(
                if (s.account.inputPreset == InputPreset.ARROWS_ZX) "Flechas + Z/X" else "WASD + Enter",
            )
            "controls.bindings" -> SettingVisualState.ReadOnly("${s.account.actionMap.bindings.size} acciones configuradas")
            "controls.runMode" -> SettingVisualState.Selector(
                if (s.account.runInputMode == RunInputMode.HOLD) "Mantener" else "Alternar",
            )
            "controls.repeatSpeed" -> SettingVisualState.Selector(
                when (s.account.menuRepeatSpeed) {
                    MenuRepeatSpeed.SLOW -> "Lento"
                    MenuRepeatSpeed.NORMAL -> "Normal"
                    MenuRepeatSpeed.FAST -> "Rápido"
                },
            )
            "controls.promptGlyphs" -> SettingVisualState.Selector(
                when (s.device.promptGlyphStyle) {
                    PromptGlyphStyle.AUTO -> "Automático"
                    PromptGlyphStyle.KEYBOARD -> "Teclado"
                    PromptGlyphStyle.XBOX -> "Xbox"
                    PromptGlyphStyle.PLAYSTATION -> "PlayStation"
                    PromptGlyphStyle.SWITCH -> "Switch"
                    PromptGlyphStyle.TOUCH -> "Táctil"
                },
            )
            "controls.mobileDpadMode" -> SettingVisualState.Selector(
                if (s.device.mobileHudLayout.dpadMode == MobileDpadMode.FIXED) "Fijo" else "Flotante",
            )
            "controls.mobileLeftHanded" -> SettingVisualState.Toggle(s.device.mobileHudLayout.leftHanded)
            "controls.haptics" -> SettingVisualState.Toggle(s.device.hapticsEnabled)

            "gameplay.textSpeed" -> SettingVisualState.Stepper(
                when (s.account.textSpeed) {
                    OptionsTextSpeed.SLOW -> "1x (Lento)"
                    OptionsTextSpeed.MID -> "2x (Medio)"
                    OptionsTextSpeed.FAST -> "3x (Rápido)"
                    OptionsTextSpeed.INSTANT -> "4x (Instant.)"
                },
            )
            "gameplay.battleAnimations" -> SettingVisualState.Toggle(s.account.battleAnimationsEnabled)
            "gameplay.battleStyle" -> SettingVisualState.Selector(
                if (s.account.battleStyle == OptionsBattleStyle.SHIFT) "Cambiar" else "Mantener",
            )
            "gameplay.confirmFleeShiny" -> SettingVisualState.Toggle(s.account.safetyConfirmations.confirmFleeShiny)
            "gameplay.rememberBattleCursor" -> SettingVisualState.Toggle(s.account.rememberLastBattleCursor)

            "social.chatOpacity" -> SettingVisualState.Stepper(pct(s.account.chat.backgroundOpacity))
            "social.duelRequests" -> SettingVisualState.Selector(permissionLabel(s.account.privacy.duelRequests))
            "social.tradeRequests" -> SettingVisualState.Selector(permissionLabel(s.account.privacy.tradeRequests))
            "social.streamerMode" -> SettingVisualState.Toggle(s.account.privacy.streamerMode)

            "accessibility.colorblindMode" -> SettingVisualState.Selector(
                when (s.account.colorblindMode) {
                    ColorblindMode.NONE -> "Desactivado"
                    ColorblindMode.PROTANOPIA -> "Protanopía"
                    ColorblindMode.DEUTERANOPIA -> "Deuteranopía"
                    ColorblindMode.TRITANOPIA -> "Tritanopía"
                },
            )
            "accessibility.reduceMotion" -> SettingVisualState.Toggle(s.account.reduceMotion)
            "accessibility.highContrastFocus" -> SettingVisualState.Toggle(s.account.highContrastFocus)
            "accessibility.singleTapHoldAssist" -> SettingVisualState.Toggle(s.account.singleTapHoldAssist)
            "system.language" -> SettingVisualState.Selector("Español")
            else -> SettingVisualState.ReadOnly("—")
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        super.applyTheme(theme)
        sidebarTabs.applyTheme(theme)
        scrollPane.style = theme.scrollPaneStyle()
        pendingDisplayBanner.applyTheme(theme)
        descriptionLabel.applyTheme(theme)
        rowWidgets.forEach { it.applyTheme(theme) }
        resetCategoryBtn.applyTheme(theme)
        cancelBtn.applyTheme(theme)
        saveBtn.applyTheme(theme)
    }

    private fun pct(v: Float): String = "${(v * 100f).roundToInt()}%"

    private fun permissionLabel(p: RequestPermission): String = when (p) {
        RequestPermission.EVERYONE -> "Todos"
        RequestPermission.FRIENDS_ONLY -> "Solo amigos"
        RequestPermission.BLOCK_ALL -> "Bloquear"
    }

    private fun shortTabTitle(cat: SettingCategory): String = when (cat) {
        SettingCategory.INTERFACE_AND_TYPOGRAPHY -> "Interfaz"
        SettingCategory.DISPLAY_AND_PERFORMANCE -> "Pantalla"
        SettingCategory.AUDIO -> "Audio"
        SettingCategory.CONTROLS_AND_INPUT -> "Controles"
        SettingCategory.GAMEPLAY_AND_BATTLE -> "Combate"
        SettingCategory.SOCIAL_CHAT_PRIVACY -> "Social"
        SettingCategory.ACCESSIBILITY -> "Accesibilidad"
        SettingCategory.LANGUAGE_AND_SYSTEM -> "Sistema"
    }

    private fun formatLogicalKey(key: LogicalKey): String = when (key) {
        LogicalKey.UP -> "Arriba"
        LogicalKey.DOWN -> "Abajo"
        LogicalKey.LEFT -> "Izquierda"
        LogicalKey.RIGHT -> "Derecha"
        LogicalKey.ENTER -> "Enter"
        LogicalKey.SPACE -> "Espacio"
        LogicalKey.ESCAPE -> "Esc"
        LogicalKey.BACKSPACE -> "Retroceso"
        LogicalKey.TAB -> "Tab"
        LogicalKey.SHIFT_LEFT -> "Shift Izq."
        LogicalKey.SHIFT_RIGHT -> "Shift Der."
        LogicalKey.NUM_1 -> "1"
        LogicalKey.NUM_2 -> "2"
        LogicalKey.NUM_3 -> "3"
        LogicalKey.NUM_4 -> "4"
        LogicalKey.ANDROID_BACK -> "Atrás"
        else -> key.name
    }

    private inline fun <reified E : Enum<E>> cycleEnum(current: E, dir: Int): E {
        val values = enumValues<E>()
        return values[(current.ordinal + dir + values.size) % values.size]
    }
}
