package com.pokemno.client.gdx.settingsui

import com.badlogic.gdx.graphics.g2d.Batch
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.Value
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
import com.pokemno.client.gdx.uikit.ButtonTone
import com.pokemno.client.gdx.uikit.FocusableButton
import com.pokemno.client.gdx.uikit.ModalWindow
import com.pokemno.client.gdx.uikit.TabStrip
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.input.ActionMap
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.InputPreset
import com.pokemno.client.input.MenuRepeatSpeed
import com.pokemno.client.input.PromptGlyphStyle
import com.pokemno.client.input.RunInputMode
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.platform.WindowMode
import com.pokemno.client.settings.ColorblindMode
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
    data class Slider(val fraction: Float, val valueLabel: String) : SettingVisualState
    data class Choice(val valueLabel: String) : SettingVisualState
}

/**
 * 2-column modern RPG settings row:
 * - Left: geometric focus caret + human-readable setting label
 * - Right: real visual control (ON/OFF pill toggle, filled progress slider bar, or arrow choice selector)
 */
private class SettingRowWidget(
    val descriptor: SettingDescriptor,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean,
    private val onStep: (Int) -> Unit,
) : Table(), Focusable, ThemeAware {

    override val focusId: String = "setting:${descriptor.id}"
    override var isFocusableEnabled: Boolean = true
    override var isFocusableVisible: Boolean = true

    var isFocused: Boolean = false
        private set

    private val caretImage = Image(theme.caretRightDrawable()).apply {
        setScaling(Scaling.fit)
        isVisible = false
    }
    private val labelWidget = ThemedLabel(descriptor.labelEs, FontRole.UI_BODY, theme)
    private val controlSlot = Table()

    // Control sub-widgets created lazily per state
    private val toggleTrack = Table()
    private val toggleThumb = Image(theme.toggleThumbDrawable()).apply { setScaling(Scaling.fit) }
    private val toggleText = ThemedLabel("OFF", FontRole.CAPTION, theme)

    private val sliderTrack = Table()
    private val sliderFill = Image(theme.sliderFillDrawable())
    private val sliderValueLabel = ThemedLabel("", FontRole.STATS_MONO, theme)

    private val leftArrow = Image(theme.caretLeftDrawable()).apply { setScaling(Scaling.fit) }
    private val rightArrow = Image(theme.caretRightDrawable()).apply { setScaling(Scaling.fit) }
    private val choiceValueLabel = ThemedLabel("", FontRole.UI_BODY, theme)

    private var currentVisual: SettingVisualState = SettingVisualState.Choice("")
    private val stageCoordTmp = Vector2()

    override val focusBounds: FocusRect
        get() {
            stageCoordTmp.set(0f, 0f)
            localToStageCoordinates(stageCoordTmp)
            val sh = stage?.height ?: 0f
            return FocusRect(
                x = stageCoordTmp.x,
                y = (sh - (stageCoordTmp.y + height)).coerceAtLeast(0f),
                width = width,
                height = height,
            )
        }

    init {
        val rowHeight = if (isMobile) 52f else 42f
        pad(6f, 12f, 6f, 12f)
        defaults().minHeight(rowHeight - 12f)
        labelWidget.setAlignment(Align.left)

        add(caretImage).size(10f, 10f).padRight(8f)
        add(labelWidget).expandX().left().padRight(12f)
        add(controlSlot).right()

        addListener(object : InputListener() {
            override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1 && isFocusableEnabled) {
                    router.onPointerHover(focusId)
                }
            }

            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                if (!isFocusableEnabled) return false
                router.onPointerHover(focusId)
                // Clicking left half of the control area steps backwards; right half steps forward
                val controlStart = controlSlot.x
                val dir = if (x >= controlStart && x < controlStart + controlSlot.width * 0.35f &&
                    currentVisual !is SettingVisualState.Toggle
                ) {
                    -1
                } else {
                    +1
                }
                onStep(dir)
                return true
            }
        })

        applyVisuals(theme)
    }

    fun bindState(state: SettingVisualState) {
        currentVisual = state
        rebuildControlVisuals()
    }

    override fun onFocusChanged(focused: Boolean) {
        isFocused = focused
        applyVisuals(theme)
    }

    override fun onActivate() {
        if (isFocusableEnabled) {
            onStep(+1)
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        applyVisuals(theme)
    }

    private fun applyVisuals(theme: ThemeEngine) {
        background = theme.buttonDrawable(
            isPrimary = false,
            isDanger = false,
            isSuccess = false,
            focused = isFocused,
            enabled = isFocusableEnabled,
        )
        caretImage.drawable = theme.caretRightDrawable(theme.palette.focusRing)
        caretImage.isVisible = isFocused
        labelWidget.applyTheme(theme)
        rebuildControlVisuals()
        invalidateHierarchy()
    }

    private fun rebuildControlVisuals() {
        controlSlot.clearChildren()
        when (val st = currentVisual) {
            is SettingVisualState.Toggle -> {
                toggleTrack.clearChildren()
                toggleTrack.background = theme.toggleTrackDrawable(st.checked)
                toggleTrack.pad(3f)
                toggleThumb.drawable = theme.toggleThumbDrawable()
                if (st.checked) {
                    toggleTrack.add().expandX()
                    toggleTrack.add(toggleThumb).size(16f, 16f)
                } else {
                    toggleTrack.add(toggleThumb).size(16f, 16f)
                    toggleTrack.add().expandX()
                }
                toggleText.setText(if (st.checked) "ON" else "OFF")
                toggleText.style = theme.labelStyle(
                    FontRole.CAPTION,
                    if (st.checked) theme.palette.success else theme.palette.textSecondary,
                )
                controlSlot.add(toggleText).width(34f).padRight(6f)
                controlSlot.add(toggleTrack).size(44f, 22f)
            }
            is SettingVisualState.Slider -> {
                val trackW = if (isMobile) 120f else 148f
                val fillW = (trackW * st.fraction.coerceIn(0f, 1f)).coerceAtLeast(if (st.fraction > 0f) 6f else 0f)
                sliderTrack.clearChildren()
                sliderTrack.background = theme.sliderTrackDrawable()
                sliderTrack.left()
                sliderFill.drawable = theme.sliderFillDrawable()
                if (fillW > 0f) {
                    sliderTrack.add(sliderFill).size(fillW, 12f).left()
                }
                sliderValueLabel.setText(st.valueLabel)
                sliderValueLabel.setAlignment(Align.right)
                sliderValueLabel.applyTheme(theme)

                controlSlot.add(sliderTrack).size(trackW, 12f).padRight(10f)
                controlSlot.add(sliderValueLabel).width(62f).right()
            }
            is SettingVisualState.Choice -> {
                val arrowColor = if (isFocused) theme.palette.focusRing else theme.palette.textSecondary
                leftArrow.drawable = theme.caretLeftDrawable(arrowColor)
                rightArrow.drawable = theme.caretRightDrawable(arrowColor)
                choiceValueLabel.setText(st.valueLabel)
                choiceValueLabel.setAlignment(Align.center)
                choiceValueLabel.style = theme.labelStyle(
                    FontRole.UI_BODY,
                    if (isFocused) theme.palette.textPrimary else theme.palette.textSecondary,
                )
                controlSlot.add(leftArrow).size(10f, 10f).padRight(8f)
                controlSlot.add(choiceValueLabel).minWidth(if (isMobile) 120f else 150f).center().padRight(8f)
                controlSlot.add(rightArrow).size(10f, 10f)
            }
        }
    }

    override fun draw(batch: Batch, parentAlpha: Float) {
        super.draw(batch, parentAlpha)
        if (isFocused && isFocusableEnabled && (router.isFocusRingVisible || theme.highContrastFocus)) {
            theme.focusRingDrawable().draw(batch, x - 2f, y - 2f, width + 4f, height + 4f)
        }
    }
}

/**
 * Modern 2-panel MMO Settings overlay (left vertical category sidebar + right 2-column controls).
 * Fully responsive via percentage constraints so it never overflows on small windows or ultrawide screens.
 */
class SettingsOverlay(
    private val settingsStore: SettingsStore,
    private val platformBridge: PlatformBridge,
    theme: ThemeEngine,
    router: InputRouter,
    private val onToast: (String) -> Unit,
) : ModalWindow("settings-overlay", "Configuración", theme, router, closeOnCancel = true) {

    private val isMobile = platformBridge.deviceProfile.isMobile
    private val categories = SettingCategory.entries.toList()
    private var activeCategory: SettingCategory = SettingCategory.INTERFACE_AND_TYPOGRAPHY

    private val sidebarPanel = Table()
    private val contentPanel = Table()
    private val categoryTitleLabel = ThemedLabel("", FontRole.TITLE, theme) { it.accentHover }
    private val hintLabel: ThemedLabel
    private val sidebarTabs: TabStrip
    private val rowsTable = Table()
    private val scrollPane: ScrollPane
    private val descriptionLabel = ThemedLabel("", FontRole.CAPTION, theme) { it.textSecondary }
    private val pendingDisplayBanner = ThemedLabel("", FontRole.CAPTION, theme) { it.danger }
    private val resetCategoryBtn: FocusableButton
    private val closeBtn: FocusableButton

    private val rowWidgets = mutableListOf<SettingRowWidget>()
    private val focusScope = FocusScope(
        scopeId = "settings-rows",
        policy = FocusPolicy.LinearVertical(wrap = true),
        onEnsureVisible = { id -> scrollToRow(id) },
    )

    init {
        clearChildren()
        panel.clearChildren()
        panel.pad(16f)
        panel.clip = true

        hintLabel = ThemedLabel(
            if (isMobile) {
                "Toca una categoría o ajusta cada opción en vivo"
            } else {
                "[Q/E] Categoría   |   [Arriba/Abajo] Navegar   |   [Izq/Der o Enter] Ajustar   |   [Esc] Cerrar"
            },
            FontRole.CAPTION,
            theme,
        ) { it.textSecondary }

        sidebarTabs = TabStrip(
            scopeId = "settings-tabs",
            tabs = categories.map { shortTabTitle(it) },
            theme = theme,
            router = router,
            isMobile = isMobile,
            vertical = true,
            ownerOverlayId = modalId,
        ) { idx ->
            activeCategory = categories[idx]
            rebuildCategoryRows()
        }

        sidebarPanel.pad(10f)
        sidebarPanel.top()
        sidebarPanel.add(ThemedLabel("Categorías", FontRole.CAPTION, theme) { it.textSecondary })
            .left().padBottom(8f).row()
        sidebarPanel.add(sidebarTabs).growX().top()

        rowsTable.top().left()
        scrollPane = ScrollPane(rowsTable, theme.scrollPaneStyle()).apply {
            setFadeScrollBars(false)
            setOverscroll(false, false)
            setScrollingDisabled(true, false)
        }

        descriptionLabel.wrap = true
        pendingDisplayBanner.isVisible = false

        resetCategoryBtn = FocusableButton(
            focusId = "settings:reset-cat",
            text = "Restablecer pestaña",
            theme = theme,
            router = router,
            isMobile = isMobile,
            tone = ButtonTone.DANGER,
            showCaretSlot = true,
        ) {
            settingsStore.resetCategory(activeCategory)
            refreshRowStates()
            onToast("Pestaña '${activeCategory.displayTitleEs}' restablecida")
        }

        closeBtn = FocusableButton(
            focusId = "settings:close",
            text = "Cerrar [Esc]",
            theme = theme,
            router = router,
            isMobile = isMobile,
            tone = ButtonTone.PRIMARY,
            showCaretSlot = true,
        ) {
            close()
        }

        contentPanel.pad(10f)
        contentPanel.top().left()
        contentPanel.add(categoryTitleLabel).left().padBottom(6f).row()
        contentPanel.add(pendingDisplayBanner).left().padBottom(4f).row()
        contentPanel.add(scrollPane).grow().padBottom(8f).row()
        contentPanel.add(descriptionLabel).growX().left()

        // Responsive 2-panel modal shell bounded cleanly to stage percentage
        val headerRow = Table()
        headerRow.add(titleLabel).left().expandX()
        headerRow.add(hintLabel).right()

        val bodySplit = Table()
        val sidebarWidth = if (isMobile) 156f else 188f
        bodySplit.add(sidebarPanel).width(sidebarWidth).growY().padRight(12f)
        bodySplit.add(contentPanel).grow()

        val footerRow = Table()
        footerRow.add(resetCategoryBtn).width(210f).left()
        footerRow.add().expandX()
        footerRow.add(closeBtn).width(180f).right()

        panel.add(headerRow).growX().padBottom(10f).row()
        panel.add(bodySplit).grow().padBottom(12f).row()
        panel.add(footerRow).growX()

        add(panel)
            .width(Value.percentWidth(if (isMobile) 0.94f else 0.80f, this))
            .height(Value.percentHeight(if (isMobile) 0.90f else 0.80f, this))
            .maxWidth(960f)
            .maxHeight(660f)

        rebuildCategoryRows()
        applyTheme(theme)
    }

    fun open(onClosed: () -> Unit = {}) {
        isVisible = true
        rebuildCategoryRows()
        router.overlayStack.push(
            OverlayNode(
                id = modalId,
                layer = OverlayLayer.MODAL,
                focusScope = focusScope,
                capturesInput = true,
                closeOnCancel = true,
                onAction = { action -> handleOverlayAction(action) },
                onClosed = {
                    settingsStore.flush()
                    isVisible = false
                    remove()
                    onClosed()
                },
            ),
        )
    }

    fun updatePendingBanner() {
        val pending = settingsStore.pendingDisplayConfirmation.value
        if (pending != null) {
            pendingDisplayBanner.isVisible = true
            pendingDisplayBanner.setText(
                "Cambio de pantalla pendiente: revierte en ${pending.remainingSeconds.roundToInt()}s (Enter para confirmar)",
            )
        } else {
            pendingDisplayBanner.isVisible = false
        }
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
        categoryTitleLabel.setText(activeCategory.displayTitleEs)
        rowsTable.clearChildren()
        rowWidgets.clear()

        val descriptors = SettingsRegistry.forCategory(activeCategory, platformBridge.deviceProfile.platform)
        for (desc in descriptors) {
            val row = SettingRowWidget(desc, theme, router, isMobile) { dir ->
                stepSetting(desc, dir)
            }
            row.bindState(visualStateFor(desc))
            rowWidgets += row
            rowsTable.add(row).growX().padBottom(6f).row()
        }

        val allFocusables = rowWidgets + listOf(resetCategoryBtn, closeBtn)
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
        updateDescriptionForCurrentFocus()
    }

    private fun updateDescriptionForCurrentFocus() {
        val desc = focusedDescriptor()
        descriptionLabel.setText(
            desc?.descriptionEs ?: "Categoría: ${activeCategory.displayTitleEs}",
        )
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
            "ui.fontFamily" -> SettingVisualState.Choice(
                when (s.account.fontFamily) {
                    FontFamilyPreset.PIXEL_CLASSIC -> "Pixel clásica"
                    FontFamilyPreset.CLEAN_SANS -> "Sans limpia"
                    FontFamilyPreset.HIGH_LEGIBILITY -> "Alta legibilidad"
                },
            )
            "ui.scale" -> SettingVisualState.Slider((s.device.uiScale - 0.80f) / 0.80f, pct(s.device.uiScale))
            "ui.fontScale" -> SettingVisualState.Slider((s.account.uiFontScale - 0.80f) / 0.80f, pct(s.account.uiFontScale))
            "ui.dialogueFontScale" -> SettingVisualState.Slider((s.account.dialogueFontScale - 0.80f) / 0.80f, pct(s.account.dialogueFontScale))
            "ui.chatFontScale" -> SettingVisualState.Slider((s.account.chatFontScale - 0.80f) / 0.80f, pct(s.account.chatFontScale))
            "ui.theme" -> SettingVisualState.Choice(
                when (s.account.theme) {
                    ThemePreset.DARK -> "Oscuro"
                    ThemePreset.LIGHT -> "Claro"
                    ThemePreset.EMERALD_CLASSIC -> "Esmeralda"
                    ThemePreset.HIGH_CONTRAST -> "Alto contraste"
                },
            )
            "ui.windowFrameType" -> SettingVisualState.Choice("Marco #${s.account.windowFrameType + 1} / 20")
            "ui.hudEditor" -> SettingVisualState.Slider(
                (s.device.mobileHudLayout.dpadOpacity - 0.15f) / 0.85f,
                pct(s.device.mobileHudLayout.dpadOpacity),
            )

            "display.windowMode" -> SettingVisualState.Choice(
                when (s.device.windowMode) {
                    WindowMode.WINDOWED -> "Ventana"
                    WindowMode.BORDERLESS -> "Sin bordes"
                    WindowMode.FULLSCREEN -> "Pantalla completa"
                },
            )
            "display.vsync" -> SettingVisualState.Toggle(s.device.vSync)
            "display.fpsLimit" -> SettingVisualState.Choice(if (s.device.fpsLimit == 0) "Sin límite" else "${s.device.fpsLimit} FPS")
            "display.mobileBatteryProfile" -> SettingVisualState.Choice(
                when (s.device.mobileBatteryProfile) {
                    MobileBatteryProfile.BATTERY_SAVER_30 -> "Ahorro (30 FPS)"
                    MobileBatteryProfile.FLUID_60 -> "Fluido (60 FPS)"
                },
            )
            "display.keepScreenOn" -> SettingVisualState.Toggle(s.device.keepScreenOn)
            "display.worldIntegerZoom" -> SettingVisualState.Choice(if (s.device.worldIntegerZoom == 0) "Automático" else "${s.device.worldIntegerZoom}x")
            "display.maxVisiblePlayers" -> SettingVisualState.Slider(s.device.maxVisiblePlayers / 150f, "${s.device.maxVisiblePlayers}")
            "display.showOtherFollowers" -> SettingVisualState.Toggle(s.device.showOtherFollowers)
            "display.nameplates" -> SettingVisualState.Choice(
                when (s.device.nameplates) {
                    NameplateVisibility.ALL -> "Todos"
                    NameplateVisibility.FRIENDS_ONLY -> "Solo amigos"
                    NameplateVisibility.NONE -> "Ninguno"
                },
            )

            "audio.master" -> SettingVisualState.Slider(s.device.audio.masterVolume, pct(s.device.audio.masterVolume))
            "audio.bgm" -> SettingVisualState.Slider(s.device.audio.bgmVolume, pct(s.device.audio.bgmVolume))
            "audio.sfx" -> SettingVisualState.Slider(s.device.audio.sfxVolume, pct(s.device.audio.sfxVolume))
            "audio.cries" -> SettingVisualState.Slider(s.device.audio.criesVolume, pct(s.device.audio.criesVolume))
            "audio.ui" -> SettingVisualState.Slider(s.device.audio.uiVolume, pct(s.device.audio.uiVolume))
            "audio.mmoAlerts" -> SettingVisualState.Slider(s.device.audio.mmoAlertsVolume, pct(s.device.audio.mmoAlertsVolume))
            "audio.muteWhenUnfocused" -> SettingVisualState.Toggle(s.device.audio.muteWhenUnfocused)
            "audio.output" -> SettingVisualState.Choice(if (s.device.audio.soundOutput == OptionsSound.STEREO) "Estéreo" else "Mono")

            "controls.preset" -> SettingVisualState.Choice(
                if (s.account.inputPreset == InputPreset.ARROWS_ZX) "Flechas + Z/X" else "WASD + Enter",
            )
            "controls.bindings" -> SettingVisualState.Choice("${s.account.actionMap.bindings.size} acciones")
            "controls.runMode" -> SettingVisualState.Choice(
                if (s.account.runInputMode == RunInputMode.HOLD) "Mantener" else "Alternar",
            )
            "controls.repeatSpeed" -> SettingVisualState.Choice(
                when (s.account.menuRepeatSpeed) {
                    MenuRepeatSpeed.SLOW -> "Lento"
                    MenuRepeatSpeed.NORMAL -> "Normal"
                    MenuRepeatSpeed.FAST -> "Rápido"
                },
            )
            "controls.promptGlyphs" -> SettingVisualState.Choice(
                when (s.device.promptGlyphStyle) {
                    PromptGlyphStyle.AUTO -> "Automático"
                    PromptGlyphStyle.KEYBOARD -> "Teclado"
                    PromptGlyphStyle.XBOX -> "Xbox"
                    PromptGlyphStyle.PLAYSTATION -> "PlayStation"
                    PromptGlyphStyle.SWITCH -> "Switch"
                    PromptGlyphStyle.TOUCH -> "Táctil"
                },
            )
            "controls.mobileDpadMode" -> SettingVisualState.Choice(
                if (s.device.mobileHudLayout.dpadMode == MobileDpadMode.FIXED) "Fijo" else "Flotante",
            )
            "controls.mobileLeftHanded" -> SettingVisualState.Toggle(s.device.mobileHudLayout.leftHanded)
            "controls.haptics" -> SettingVisualState.Toggle(s.device.hapticsEnabled)

            "gameplay.textSpeed" -> SettingVisualState.Choice(
                when (s.account.textSpeed) {
                    OptionsTextSpeed.SLOW -> "Lento"
                    OptionsTextSpeed.MID -> "Medio"
                    OptionsTextSpeed.FAST -> "Rápido"
                    OptionsTextSpeed.INSTANT -> "Instantáneo"
                },
            )
            "gameplay.battleAnimations" -> SettingVisualState.Toggle(s.account.battleAnimationsEnabled)
            "gameplay.battleStyle" -> SettingVisualState.Choice(
                if (s.account.battleStyle == OptionsBattleStyle.SHIFT) "Cambiar" else "Mantener",
            )
            "gameplay.confirmFleeShiny" -> SettingVisualState.Toggle(s.account.safetyConfirmations.confirmFleeShiny)
            "gameplay.rememberBattleCursor" -> SettingVisualState.Toggle(s.account.rememberLastBattleCursor)

            "social.chatOpacity" -> SettingVisualState.Slider(
                (s.account.chat.backgroundOpacity - 0.20f) / 0.80f,
                pct(s.account.chat.backgroundOpacity),
            )
            "social.duelRequests" -> SettingVisualState.Choice(permissionLabel(s.account.privacy.duelRequests))
            "social.tradeRequests" -> SettingVisualState.Choice(permissionLabel(s.account.privacy.tradeRequests))
            "social.streamerMode" -> SettingVisualState.Toggle(s.account.privacy.streamerMode)

            "accessibility.colorblindMode" -> SettingVisualState.Choice(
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
            "system.language" -> SettingVisualState.Choice("Español")
            else -> SettingVisualState.Choice("—")
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        super.applyTheme(theme)
        sidebarPanel.background = theme.sidebarDrawable()
        contentPanel.background = theme.panelDrawable()
        scrollPane.style = theme.scrollPaneStyle()
        categoryTitleLabel.applyTheme(theme)
        hintLabel.applyTheme(theme)
        descriptionLabel.applyTheme(theme)
        pendingDisplayBanner.applyTheme(theme)
        sidebarTabs.applyTheme(theme)
        rowWidgets.forEach { it.applyTheme(theme) }
        resetCategoryBtn.applyTheme(theme)
        closeBtn.applyTheme(theme)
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

    private inline fun <reified E : Enum<E>> cycleEnum(current: E, dir: Int): E {
        val values = enumValues<E>()
        return values[(current.ordinal + dir + values.size) % values.size]
    }
}
