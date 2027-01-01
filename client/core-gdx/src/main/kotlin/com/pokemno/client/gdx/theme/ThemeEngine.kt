package com.pokemno.client.gdx.theme

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.NinePatch
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.utils.Drawable
import com.badlogic.gdx.scenes.scene2d.utils.NinePatchDrawable
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Disposable
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.settings.ClientSettings

enum class UiButtonVariant {
    STANDARD,
    DANGER,
    MENU_ROW,
    MENU_ROW_DANGER,
    ESC_MENU_TILE,
    ESC_MENU_DANGER,
    ESC_HEADER_BTN,
    BATTLE_COMMAND,
    ICON,
}

enum class UiTabStyle {
    CLASSIC_TOP,
    BAG_TRAPEZOID,
    SIDEBAR_VERTICAL,
    CHAT_COMPACT,
}

enum class HpTone {
    HIGH,
    MID,
    LOW,
    DISABLED,
}

/**
 * Single centralized Theme Engine for the entire client UI.
 * All surfaces, 1px borders, state drawables (normal/hover/pressed/selected/disabled),
 * typography, spacing, sizes, and pixel-art icons are sourced exclusively from `tokens`.
 */
class ThemeEngine : Disposable {

    val fontProvider: FontProvider = FontProvider()
    val icons: IconAtlas = IconAtlas()

    private val whiteTexture: Texture = createSolidTexture(Color.WHITE)

    private val activeBakedTextures = mutableListOf<Texture>()
    private val retiredBakedTextures = mutableListOf<Texture>()

    var tokens: DesignTokens = DesignTokens.forPreset(
        preset = ClientSettings().account.theme,
        highContrastFocus = false,
        colorblindMode = ClientSettings().account.colorblindMode,
    )
        private set

    var palette: ThemePalette = ThemePalette.fromTokens(tokens)
        private set

    var dialogueFrameType: Int = 0
        private set

    var highContrastFocus: Boolean = false
        private set

    var reduceMotion: Boolean = false
        private set

    var version: Int = 0
        private set

    // Baked flat utilitarian drawables
    private lateinit var windowBodyPatch: Drawable
    private lateinit var windowHeaderPatch: Drawable
    private lateinit var windowSubPanelPatch: Drawable
    private lateinit var labelCellPatch: Drawable
    private lateinit var hudRestPatch: Drawable
    private lateinit var hudActivePatch: Drawable
    private lateinit var popupPanelPatch: Drawable
    private lateinit var escMenuPanelPatch: Drawable
    private lateinit var escMenuBadgePatch: Drawable
    private lateinit var partyPopoverPatch: Drawable
    private lateinit var partySpriteBoxPatch: Drawable
    private lateinit var partyHintPillPatch: Drawable
    private lateinit var dockBarPatch: Drawable
    private lateinit var dialoguePatch: Drawable
    private lateinit var dialogueBubblePatch: Drawable
    private lateinit var dialogueTailDrawable: Drawable
    private lateinit var dialogueChoicePanelPatch: Drawable
    private lateinit var dialogueChoiceRowPatches: Map<UiControlState, Drawable>
    private lateinit var pcSidebarPatch: Drawable
    private lateinit var pcPreviewBoxPatch: Drawable
    private lateinit var pcStoragePatch: Drawable
    private lateinit var pcSlotPatches: Map<UiControlState, Drawable>
    private lateinit var pcPartySlotPatches: Map<UiControlState, Drawable>
    private lateinit var pcEmptySlotPatch: Drawable

    private lateinit var standardBtnPatches: Map<UiControlState, Drawable>
    private lateinit var dangerBtnPatches: Map<UiControlState, Drawable>
    private lateinit var menuRowPatches: Map<UiControlState, Drawable>
    private lateinit var escTilePatches: Map<UiControlState, Drawable>
    private lateinit var escDangerPatches: Map<UiControlState, Drawable>
    private lateinit var escHeaderBtnPatches: Map<UiControlState, Drawable>
    private lateinit var battleBtnPatches: Map<UiControlState, Drawable>
    private lateinit var iconBtnPatches: Map<UiControlState, Drawable>
    private lateinit var battleCornerBracketPatch: Drawable
    private lateinit var battleBottomBarPatch: Drawable
    private lateinit var battleHudLightStripPatch: Drawable
    private lateinit var battleHudDarkStripPatch: Drawable
    private lateinit var battleEffectPillPatch: Drawable
    private lateinit var battleHotbarPatch: Drawable
    private lateinit var battleArenaBackdropDrawable: Drawable

    private lateinit var classicTabPatches: Map<UiControlState, Drawable>
    private lateinit var bagTrapezoidTabPatches: Map<UiControlState, Drawable>
    private lateinit var chatTabPatches: Map<UiControlState, Drawable>
    private lateinit var sidebarTabPatches: Map<UiControlState, Drawable>
    private lateinit var bagSearchInputPatches: Map<UiControlState, Drawable>

    private lateinit var listContainerPatch: Drawable
    private lateinit var listRowPatches: Map<UiControlState, Drawable>
    private lateinit var listRowAltPatch: Drawable

    private lateinit var slotPatches: Map<UiControlState, Drawable>
    private lateinit var slotOwnedPatch: Drawable
    private lateinit var slotTradeOwnedPatch: Drawable

    private lateinit var hpTrackPatch: Drawable
    private lateinit var hpFillPatches: Map<HpTone, Drawable>
    private lateinit var expTrackPatch: Drawable
    private lateinit var expFillPatch: Drawable

    private lateinit var tooltipLightPatch: Drawable
    private lateinit var tooltipDarkPatch: Drawable
    private lateinit var tooltipKeyBadgePatch: Drawable
    private lateinit var tooltipLightPointer: Drawable
    private lateinit var tooltipDarkPointer: Drawable
    private lateinit var tooltipLightUpPointer: Drawable
    private lateinit var tooltipDarkUpPointer: Drawable

    private lateinit var hotbarSlotPatches: Map<UiControlState, Drawable>
    private lateinit var hotbarEmptyPatch: Drawable
    private lateinit var partySlotPatches: Map<UiControlState, Drawable>
    private lateinit var nameplatePatch: Drawable

    private lateinit var chatPanelPatch: Drawable
    private lateinit var chatInputPatches: Map<UiControlState, Drawable>
    private lateinit var chatCollapsedPatches: Map<UiControlState, Drawable>

    private lateinit var focusRingPatch: Drawable
    private lateinit var settingControlPatches: Map<UiControlState, Drawable>
    private lateinit var settingCheckOffPatches: Map<UiControlState, Drawable>
    private lateinit var toggleTrackOnPatch: Drawable
    private lateinit var toggleTrackOffPatch: Drawable
    private lateinit var sliderTrackPatch: Drawable
    private lateinit var sliderFillPatch: Drawable

    private lateinit var trainerCardFramePatch: Drawable
    private lateinit var trainerCardHeaderPatch: Drawable
    private lateinit var trainerCardNamePlatePatch: Drawable
    private lateinit var trainerCardIssuedTabDrawable: Drawable
    private lateinit var trainerCardPortraitBoxDrawable: Drawable
    private lateinit var trainerCardBadgeTrayPatch: Drawable
    private lateinit var trainerCardBadgeSlotPatches: Map<UiControlState, Drawable>

    private lateinit var preGameAnnouncementPatches: Map<UiControlState, Drawable>
    private lateinit var preGameCharCardPatches: Map<UiControlState, Drawable>
    private lateinit var preGameCharCardEmptyPatch: Drawable

    private var lastAppliedVisualSignature: String = ""

    init {
        rebuildBakedDrawables()
    }

    fun syncWith(settings: ClientSettings): Boolean {
        val acc = settings.account
        val dev = settings.device
        val sig = listOf(
            acc.fontFamily,
            acc.uiFontScale,
            acc.dialogueFontScale,
            acc.chatFontScale,
            acc.theme,
            acc.windowFrameType,
            acc.colorblindMode,
            acc.highContrastFocus,
            acc.reduceMotion,
            dev.uiScale,
        ).joinToString("|")

        val fontsRebuilt = fontProvider.ensureLoaded(acc)
        if (sig == lastAppliedVisualSignature && !fontsRebuilt) {
            return false
        }

        tokens = DesignTokens.forPreset(
            preset = acc.theme,
            highContrastFocus = acc.highContrastFocus,
            colorblindMode = acc.colorblindMode,
        )
        palette = ThemePalette.fromTokens(tokens)
        dialogueFrameType = acc.windowFrameType
        highContrastFocus = acc.highContrastFocus
        reduceMotion = acc.reduceMotion
        rebuildBakedDrawables()
        lastAppliedVisualSignature = sig
        version++
        return true
    }

    fun disposeRetiredAssets() {
        fontProvider.disposeRetiredFonts()
        retiredBakedTextures.forEach { it.dispose() }
        retiredBakedTextures.clear()
    }

    fun font(role: FontRole): BitmapFont = fontProvider.fontFor(role)

    fun solidDrawable(color: Color): Drawable =
        TextureRegionDrawable(TextureRegion(whiteTexture)).tint(color)

    fun labelStyle(role: FontRole = FontRole.UI_BODY, color: Color = tokens.colors.textPrimary): Label.LabelStyle =
        Label.LabelStyle(font(role), color)

    fun scrollPaneStyle(): ScrollPane.ScrollPaneStyle {
        val w = tokens.sizes.scrollbarWidth
        val thumb = solidDrawable(tokens.colors.scrollbarThumb).apply {
            minWidth = w
            minHeight = tokens.sizes.iconLg
        }
        val track = solidDrawable(tokens.colors.scrollbarTrack).apply {
            minWidth = w
        }
        return ScrollPane.ScrollPaneStyle().apply {
            vScroll = track
            vScrollKnob = thumb
        }
    }

    // Window & surface drawables
    fun windowBodyDrawable(): Drawable = windowBodyPatch
    fun windowHeaderDrawable(): Drawable = windowHeaderPatch
    fun windowSubPanelDrawable(): Drawable = windowSubPanelPatch
    fun labelCellDrawable(): Drawable = labelCellPatch
    fun settingControlDrawable(state: UiControlState, offState: Boolean = false): Drawable =
        if (offState) settingCheckOffPatches.getValue(state) else settingControlPatches.getValue(state)
    fun hudRestDrawable(): Drawable = hudRestPatch
    fun hudActiveDrawable(): Drawable = hudActivePatch
    fun popupPanelDrawable(): Drawable = popupPanelPatch
    fun escMenuPanelDrawable(): Drawable = escMenuPanelPatch
    fun escMenuBadgeDrawable(): Drawable = escMenuBadgePatch
    fun partyPopoverDrawable(): Drawable = partyPopoverPatch
    fun partySpriteBoxDrawable(): Drawable = partySpriteBoxPatch
    fun partyHintPillDrawable(): Drawable = partyHintPillPatch
    fun dockBarDrawable(): Drawable = dockBarPatch
    fun dialogueBubbleDrawable(): Drawable = dialogueBubblePatch
    fun dialogueTailDrawable(): Drawable = dialogueTailDrawable
    fun dialogueChoicePanelDrawable(): Drawable = dialogueChoicePanelPatch
    fun dialogueChoiceRowDrawable(state: UiControlState): Drawable = dialogueChoiceRowPatches.getValue(state)
    fun pcSidebarDrawable(): Drawable = pcSidebarPatch
    fun pcPreviewBoxDrawable(): Drawable = pcPreviewBoxPatch
    fun pcStorageDrawable(): Drawable = pcStoragePatch
    fun pcSlotDrawable(state: UiControlState, isParty: Boolean, isEmpty: Boolean): Drawable = when {
        isEmpty && state == UiControlState.NORMAL -> pcEmptySlotPatch
        isParty -> pcPartySlotPatches.getValue(state)
        else -> pcSlotPatches.getValue(state)
    }

    // Component drawables by 5 explicit states
    fun buttonStateDrawable(variant: UiButtonVariant, state: UiControlState): Drawable = when (variant) {
        UiButtonVariant.STANDARD -> standardBtnPatches.getValue(state)
        UiButtonVariant.DANGER -> dangerBtnPatches.getValue(state)
        UiButtonVariant.MENU_ROW, UiButtonVariant.MENU_ROW_DANGER -> menuRowPatches.getValue(state)
        UiButtonVariant.ESC_MENU_TILE -> escTilePatches.getValue(state)
        UiButtonVariant.ESC_MENU_DANGER -> escDangerPatches.getValue(state)
        UiButtonVariant.ESC_HEADER_BTN -> escHeaderBtnPatches.getValue(state)
        UiButtonVariant.BATTLE_COMMAND -> battleBtnPatches.getValue(state)
        UiButtonVariant.ICON -> iconBtnPatches.getValue(state)
    }

    fun buttonTextColor(variant: UiButtonVariant, state: UiControlState): Color {
        val c = tokens.colors
        if (state == UiControlState.DISABLED) return c.textDisabled
        return when (variant) {
            UiButtonVariant.MENU_ROW, UiButtonVariant.ESC_MENU_TILE -> when (state) {
                UiControlState.HOVER, UiControlState.PRESSED, UiControlState.SELECTED ->
                    if (variant == UiButtonVariant.ESC_MENU_TILE && state != UiControlState.SELECTED) c.textPrimary else c.menuRowHoverText
                else -> c.textPrimary
            }
            UiButtonVariant.MENU_ROW_DANGER, UiButtonVariant.ESC_MENU_DANGER -> when (state) {
                UiControlState.SELECTED -> c.menuRowHoverText
                UiControlState.HOVER, UiControlState.PRESSED ->
                    if (variant == UiButtonVariant.MENU_ROW_DANGER) c.menuRowHoverText else c.dangerText
                else -> c.dangerText
            }
            UiButtonVariant.DANGER -> c.dangerText
            else -> c.textPrimary
        }
    }

    fun battleCornerBracketDrawable(): Drawable = battleCornerBracketPatch
    fun battleBottomBarDrawable(): Drawable = battleBottomBarPatch
    fun battleHudLightStripDrawable(): Drawable = battleHudLightStripPatch
    fun battleHudDarkStripDrawable(): Drawable = battleHudDarkStripPatch
    fun battleEffectPillDrawable(): Drawable = battleEffectPillPatch
    fun battleHotbarDrawable(): Drawable = battleHotbarPatch
    fun battleArenaBackdropDrawable(): Drawable = battleArenaBackdropDrawable

    fun tabStateDrawable(style: UiTabStyle, state: UiControlState): Drawable = when (style) {
        UiTabStyle.CLASSIC_TOP -> classicTabPatches.getValue(state)
        UiTabStyle.BAG_TRAPEZOID -> bagTrapezoidTabPatches.getValue(state)
        UiTabStyle.SIDEBAR_VERTICAL -> sidebarTabPatches.getValue(state)
        UiTabStyle.CHAT_COMPACT -> chatTabPatches.getValue(state)
    }

    fun bagSearchInputDrawable(state: UiControlState): Drawable = bagSearchInputPatches.getValue(state)

    fun listContainerDrawable(): Drawable = listContainerPatch
    fun listRowDrawable(state: UiControlState, alternate: Boolean = false): Drawable =
        if (state == UiControlState.NORMAL && alternate) listRowAltPatch else listRowPatches.getValue(state)

    fun slotStateDrawable(state: UiControlState, ownedBorder: Boolean = false): Drawable =
        if (state == UiControlState.NORMAL && ownedBorder) slotOwnedPatch else slotPatches.getValue(state)

    fun pokedexTileDrawable(state: UiControlState, caughtOt: Boolean, ownedNonOt: Boolean): Drawable = when {
        state == UiControlState.SELECTED || state == UiControlState.HOVER -> slotTradeOwnedPatch
        caughtOt -> slotOwnedPatch
        ownedNonOt -> slotTradeOwnedPatch
        else -> slotPatches.getValue(state)
    }

    fun trainerCardFrameDrawable(): Drawable = trainerCardFramePatch
    fun trainerCardHeaderDrawable(): Drawable = trainerCardHeaderPatch
    fun trainerCardNamePlateDrawable(): Drawable = trainerCardNamePlatePatch
    fun trainerCardIssuedTabDrawable(): Drawable = trainerCardIssuedTabDrawable
    fun trainerCardPortraitBoxDrawable(): Drawable = trainerCardPortraitBoxDrawable
    fun trainerCardBadgeTrayDrawable(): Drawable = trainerCardBadgeTrayPatch
    fun trainerCardBadgeSlotDrawable(state: UiControlState): Drawable = trainerCardBadgeSlotPatches.getValue(state)
    fun preGameAnnouncementDrawable(state: UiControlState): Drawable = preGameAnnouncementPatches.getValue(state)
    fun preGameCharCardDrawable(state: UiControlState, empty: Boolean = false): Drawable =
        if (empty && state == UiControlState.NORMAL) preGameCharCardEmptyPatch else preGameCharCardPatches.getValue(state)

    fun hpTrackDrawable(): Drawable = hpTrackPatch
    fun hpFillDrawable(tone: HpTone): Drawable = hpFillPatches.getValue(tone)
    fun expTrackDrawable(): Drawable = expTrackPatch
    fun expFillDrawable(): Drawable = expFillPatch

    fun tooltipLightDrawable(): Drawable = tooltipLightPatch
    fun tooltipDarkDrawable(): Drawable = tooltipDarkPatch
    fun tooltipKeyBadgeDrawable(): Drawable = tooltipKeyBadgePatch
    fun tooltipPointerDrawable(light: Boolean, pointUp: Boolean = false): Drawable = when {
        pointUp && light -> tooltipLightUpPointer
        pointUp && !light -> tooltipDarkUpPointer
        light -> tooltipLightPointer
        else -> tooltipDarkPointer
    }

    fun hotbarSlotDrawable(occupied: Boolean, state: UiControlState): Drawable =
        if (!occupied && state == UiControlState.NORMAL) hotbarEmptyPatch else hotbarSlotPatches.getValue(state)

    fun partySlotDrawable(state: UiControlState): Drawable = partySlotPatches.getValue(state)
    fun nameplateDrawable(): Drawable = nameplatePatch

    fun chatPanelDrawable(): Drawable = chatPanelPatch
    fun chatInputDrawable(state: UiControlState): Drawable = chatInputPatches.getValue(state)
    fun chatCollapsedDrawable(state: UiControlState): Drawable = chatCollapsedPatches.getValue(state)

    // Backwards-compatible hooks for existing overlays before Fase 3 migration
    fun modalPanelDrawable(): Drawable = windowBodyPatch
    fun panelDrawable(): Drawable = windowSubPanelPatch
    fun sidebarDrawable(): Drawable = windowBodyPatch
    fun dialogueDrawable(): Drawable = dialoguePatch
    fun focusRingDrawable(): Drawable = focusRingPatch
    fun toggleTrackDrawable(enabled: Boolean): Drawable = if (enabled) toggleTrackOnPatch else toggleTrackOffPatch
    fun toggleThumbDrawable(): Drawable = icons.drawable(UiIcon.CHECKMARK, tokens.colors.checkGreen)
    fun sliderTrackDrawable(): Drawable = sliderTrackPatch
    fun sliderFillDrawable(): Drawable = sliderFillPatch
    fun caretRightDrawable(color: Color = tokens.colors.menuRowHoverBg): Drawable =
        icons.drawable(UiIcon.CARET_RIGHT, color)
    fun caretLeftDrawable(color: Color = tokens.colors.textSecondary): Drawable =
        icons.drawable(UiIcon.CARET_LEFT, color)

    fun buttonDrawable(
        isPrimary: Boolean,
        isDanger: Boolean,
        isSuccess: Boolean,
        focused: Boolean,
        enabled: Boolean,
    ): Drawable {
        val state = when {
            !enabled -> UiControlState.DISABLED
            focused -> UiControlState.SELECTED
            else -> UiControlState.NORMAL
        }
        return when {
            isDanger -> dangerBtnPatches.getValue(state)
            isPrimary || isSuccess -> standardBtnPatches.getValue(if (enabled) UiControlState.SELECTED else UiControlState.DISABLED)
            else -> standardBtnPatches.getValue(state)
        }
    }

    private fun rebuildBakedDrawables() {
        retiredBakedTextures.addAll(activeBakedTextures)
        activeBakedTextures.clear()

        val c = tokens.colors
        val b = tokens.borders
        val rWin = b.cornerRadiusWindow
        val rCtrl = b.cornerRadiusControl
        val rSlot = b.cornerRadiusSlot
        val t = b.thinPx

        windowBodyPatch = bakeFlatBox(16, rWin, t, c.windowBodyBg, c.windowBorder)
        windowHeaderPatch = bakeHeaderBar(16, c.windowHeaderBg, c.windowHeaderTopLine, c.windowBorder)
        windowSubPanelPatch = bakeFlatBox(16, rSlot, t, c.windowSubPanelBg, c.windowInnerBorder)
        labelCellPatch = bakeFlatBox(16, rCtrl, t, c.labelCellBg, c.labelCellBorder)

        hudRestPatch = bakeFlatBox(16, rCtrl, t, c.hudRestBg, c.hudRestBorder)
        hudActivePatch = bakeFlatBox(16, rCtrl, t, c.hudActiveBg, c.popupBorder)
        popupPanelPatch = bakeFlatBox(16, rWin, t, c.popupBg, c.popupBorder)
        escMenuPanelPatch = bakeFlatBox(16, rWin, t, c.escMenuBg, c.escMenuBorder)
        escMenuBadgePatch = bakeFlatBox(12, rSlot, 0, c.escMenuBadgeBg, c.escMenuBadgeBg)
        partyPopoverPatch = bakeFlatBox(16, rWin, t, c.partyPopoverBg, c.partyPopoverBorder)
        partySpriteBoxPatch = bakeFlatBox(16, rCtrl, 0, c.partySpriteBoxBg, c.partySpriteBoxBg)
        partyHintPillPatch = bakeFlatBox(12, rCtrl, t, c.partyPopoverBg, c.partyHintPillBorder)
        dockBarPatch = bakeFlatBox(16, rWin, t, c.dockBg, c.dockBorder)

        val frameBorder = ThemePalette.dialogueFrameAccent(dialogueFrameType, c.windowBorder)
        dialoguePatch = bakeFlatBox(16, rWin, t, c.hudActiveBg, frameBorder)
        dialogueBubblePatch = bakeSpeechBubble(
            radius = tokens.sizes.dialogueBubbleCornerRadius,
            bgColor = c.dialogueBubbleBg,
            borderColor = c.dialogueBubbleBorder,
        )
        dialogueTailDrawable = bakeSpeechTail(c.dialogueBubbleBg, c.dialogueBubbleBorder)
        dialogueChoicePanelPatch = bakeFlatBox(16, rWin, t, c.dialogueChoicePanelBg, c.dialogueChoicePanelBorder)
        dialogueChoiceRowPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rCtrl, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
            UiControlState.HOVER to bakeFlatBox(14, rCtrl, t, c.dialogueChoiceSelectedBg, c.dialogueChoiceSelectedBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rCtrl, t, c.controlPressedBg, c.dialogueChoiceSelectedBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rCtrl, t, c.dialogueChoiceSelectedBg, c.dialogueChoiceSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rCtrl, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
        )

        // PC Deposit Box (9139-9151)
        pcSidebarPatch = bakeFlatBox(14, 0, t, c.pcSidebarBg, c.windowBorder)
        pcPreviewBoxPatch = bakeFlatBox(14, 0, t, c.pcPreviewBoxBg, c.windowBorder)
        pcStoragePatch = bakeFlatBox(14, 0, 0, c.pcStorageBg, c.pcStorageBg)
        pcEmptySlotPatch = bakeFlatBox(14, rSlot, t, c.pcSlotEmptyBg, c.pcSlotBorder)
        pcSlotPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rSlot, t, c.pcSlotBg, c.pcSlotBorder),
            UiControlState.HOVER to bakeFlatBox(14, rSlot, t, c.pcSlotHoverBg, c.slotHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rSlot, t, c.pcSlotEmptyBg, c.slotSelectedBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rSlot, t, c.pcSlotSelectedBg, c.slotSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rSlot, t, c.pcSlotEmptyBg, c.pcSlotBorder),
        )
        pcPartySlotPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rSlot, t, c.pcSlotPartyBg, c.controlHoverBorder),
            UiControlState.HOVER to bakeFlatBox(14, rSlot, t, c.pcSlotHoverBg, c.slotHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rSlot, t, c.pcSlotEmptyBg, c.slotSelectedBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rSlot, t, c.pcSlotSelectedBg, c.slotSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rSlot, t, c.pcSlotEmptyBg, c.pcSlotBorder),
        )

        // 1. Standard button (5 states)
        standardBtnPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rCtrl, t, c.controlBg, c.controlBorder),
            UiControlState.HOVER to bakeFlatBox(16, rCtrl, t, c.controlHoverBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(16, rCtrl, t, c.controlPressedBg, c.controlPressedBorder),
            UiControlState.SELECTED to bakeFlatBox(16, rCtrl, t, c.controlSelectedBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(16, rCtrl, t, c.controlDisabledBg, c.controlDisabledBorder),
        )

        // 2. Danger / Exit button (5 states)
        dangerBtnPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rCtrl, t, c.dangerBg, c.controlBorder),
            UiControlState.HOVER to bakeFlatBox(16, rCtrl, t, c.dangerHoverBg, c.dangerText),
            UiControlState.PRESSED to bakeFlatBox(16, rCtrl, t, c.dangerPressedBg, c.controlPressedBorder),
            UiControlState.SELECTED to bakeFlatBox(16, rCtrl, t, c.dangerSelectedBg, c.dangerText),
            UiControlState.DISABLED to bakeFlatBox(16, rCtrl, t, c.controlDisabledBg, c.controlDisabledBorder),
        )

        // 3. Menu popup row (5 states — amber/gold highlight #F0BF4D)
        menuRowPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(12, rCtrl, 0, c.menuRowBg, c.menuRowBg),
            UiControlState.HOVER to bakeFlatBox(12, rCtrl, 0, c.menuRowHoverBg, c.menuRowHoverBg),
            UiControlState.PRESSED to bakeFlatBox(12, rCtrl, 0, c.menuRowPressedBg, c.menuRowPressedBg),
            UiControlState.SELECTED to bakeFlatBox(12, rCtrl, 0, c.menuRowSelectedBg, c.menuRowSelectedBg),
            UiControlState.DISABLED to bakeFlatBox(12, rCtrl, 0, c.menuRowBg, c.menuRowBg),
        )

        // 3b. Esc Menu 4-column tiles (9025/9030: matte #2A2E3C tiles + warm amber selected)
        escTilePatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rCtrl, 0, c.escMenuTileBg, c.escMenuTileBg),
            UiControlState.HOVER to bakeFlatBox(16, rCtrl, t, c.escMenuTileHoverBg, c.escMenuBorder),
            UiControlState.PRESSED to bakeFlatBox(16, rCtrl, t, c.escMenuTilePressedBg, c.popupBorder),
            UiControlState.SELECTED to bakeFlatBox(16, rCtrl, 0, c.menuRowSelectedBg, c.menuRowSelectedBg),
            UiControlState.DISABLED to bakeFlatBox(16, rCtrl, 0, c.controlDisabledBg, c.controlDisabledBg),
        )
        escDangerPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rCtrl, 0, c.escMenuDangerBg, c.escMenuDangerBg),
            UiControlState.HOVER to bakeFlatBox(16, rCtrl, t, c.escMenuDangerHoverBg, c.dangerText),
            UiControlState.PRESSED to bakeFlatBox(16, rCtrl, t, c.escMenuDangerPressedBg, c.dangerText),
            UiControlState.SELECTED to bakeFlatBox(16, rCtrl, 0, c.menuRowSelectedBg, c.menuRowSelectedBg),
            UiControlState.DISABLED to bakeFlatBox(16, rCtrl, 0, c.controlDisabledBg, c.controlDisabledBg),
        )
        escHeaderBtnPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rCtrl, t, c.escMenuHeaderBtnBg, c.escMenuBorder),
            UiControlState.HOVER to bakeFlatBox(16, rCtrl, t, c.escMenuHeaderBtnHoverBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(16, rCtrl, t, c.escMenuHeaderBtnPressedBg, c.controlPressedBorder),
            UiControlState.SELECTED to bakeFlatBox(16, rCtrl, t, c.escMenuHeaderBtnHoverBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(16, rCtrl, t, c.controlDisabledBg, c.controlDisabledBorder),
        )
        // 4. Battle 2x2 command button (5 states)
        battleBtnPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, 0, t, c.battleBtnBg, c.battleBtnBorder),
            UiControlState.HOVER to bakeFlatBox(16, 0, t, c.battleBtnHoverBg, c.battleBtnBorder),
            UiControlState.PRESSED to bakeFlatBox(16, 0, t, c.battleBtnPressedBg, c.battleBtnBorder),
            UiControlState.SELECTED to bakeFlatBox(16, 0, t, c.battleBtnSelectedBg, c.battleBtnBorder),
            UiControlState.DISABLED to bakeFlatBox(16, 0, t, c.controlDisabledBg, c.controlDisabledBorder),
        )
        battleCornerBracketPatch = bakeCornerBrackets(
            20,
            b.cornerBracketLengthPx,
            b.cornerBracketThicknessPx,
            c.battleSelectedCorner,
        )
        battleBottomBarPatch = bakeFlatBox(12, 0, 0, c.battleBarBg, c.battleBarBg)
        battleHudLightStripPatch = bakeFlatBox(12, 0, t, c.battleHudPlateLight, c.battleHudPlateBorder)
        battleHudDarkStripPatch = bakeFlatBox(12, 0, t, c.battleHudPlateDark, c.battleHudPlateBorder)
        battleEffectPillPatch = bakeFlatBox(10, rSlot, 0, c.battleEffectPillBg, c.battleEffectPillBg)
        battleHotbarPatch = bakeFlatBox(14, rWin, t, c.battleHotbarBg, c.battleHotbarBorder)
        battleArenaBackdropDrawable = bakeBattleArenaBackdrop(c)

        // 5. Icon button (5 states)
        iconBtnPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rCtrl, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
            UiControlState.HOVER to bakeFlatBox(14, rCtrl, t, c.dockActiveBg, c.popupDivider),
            UiControlState.PRESSED to bakeFlatBox(14, rCtrl, t, c.windowSubPanelBg, c.popupBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rCtrl, t, c.dockActiveBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rCtrl, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
        )

        // Tabs (5 states per style)
        classicTabPatches = mapOf(
            UiControlState.NORMAL to bakeTopTab(16, c.tabInactiveBg, c.windowBorder, openBottom = false),
            UiControlState.HOVER to bakeTopTab(16, c.tabHoverBg, c.controlHoverBorder, openBottom = false),
            UiControlState.PRESSED to bakeTopTab(16, c.tabPressedBg, c.windowBorder, openBottom = false),
            UiControlState.SELECTED to bakeTopTab(16, c.tabActiveBg, c.windowBorder, openBottom = true),
            UiControlState.DISABLED to bakeTopTab(16, c.tabDisabledBg, c.controlDisabledBorder, openBottom = false),
        )
        bagTrapezoidTabPatches = mapOf(
            UiControlState.NORMAL to bakeTrapezoidTab(c.tabInactiveBg, c.windowBorder, topHighlight = null, openBottom = false),
            UiControlState.HOVER to bakeTrapezoidTab(c.tabHoverBg, c.controlHoverBorder, topHighlight = null, openBottom = false),
            UiControlState.PRESSED to bakeTrapezoidTab(c.tabPressedBg, c.windowBorder, topHighlight = null, openBottom = false),
            UiControlState.SELECTED to bakeTrapezoidTab(c.windowHeaderBg, c.windowBorder, topHighlight = c.windowHeaderTopLine, openBottom = true),
            UiControlState.DISABLED to bakeTrapezoidTab(c.tabDisabledBg, c.controlDisabledBorder, topHighlight = null, openBottom = false),
        )
        bagSearchInputPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rCtrl, t, c.bagSearchBg, c.bagSearchBorder),
            UiControlState.HOVER to bakeFlatBox(14, rCtrl, t, c.bagSearchBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rCtrl, t, c.bagSearchBg, c.bagSearchFocusBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rCtrl, t, c.bagSearchBg, c.bagSearchFocusBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rCtrl, t, c.controlDisabledBg, c.controlDisabledBorder),
        )
        // Chat tabs (8594: inactive tabs have NO box; ONLY active tab has subtle slate pill)
        chatTabPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(12, 0, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
            UiControlState.HOVER to bakeFlatBox(12, rCtrl, 0, c.chatTabHoverBg, c.chatTabHoverBg),
            UiControlState.PRESSED to bakeFlatBox(12, rCtrl, 0, c.chatInputBg, c.chatInputBg),
            UiControlState.SELECTED to bakeFlatBox(12, rCtrl, 0, c.chatTabActiveBg, c.chatTabActiveBg),
            UiControlState.DISABLED to bakeFlatBox(12, 0, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
        )
        sidebarTabPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(12, 0, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
            UiControlState.HOVER to bakeFlatBox(12, rSlot, 0, c.windowSubPanelBg, c.windowSubPanelBg),
            UiControlState.PRESSED to bakeFlatBox(12, rSlot, 0, c.listRowPressedBg, c.listRowPressedBg),
            UiControlState.SELECTED to bakeFlatBox(12, 0, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
            UiControlState.DISABLED to bakeFlatBox(12, 0, 0, Color(0f, 0f, 0f, 0f), Color(0f, 0f, 0f, 0f)),
        )

        // List
        listContainerPatch = bakeFlatBox(16, rSlot, t, c.listBg, c.windowInnerBorder)
        listRowAltPatch = bakeFlatBox(14, rSlot, t, c.listRowAltBg, c.windowInnerBorder)
        listRowPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rSlot, t, c.listRowBg, c.windowInnerBorder),
            UiControlState.HOVER to bakeFlatBox(14, rSlot, t, c.listRowHoverBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rSlot, t, c.listRowPressedBg, c.controlPressedBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rSlot, t, c.listRowSelectedBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rSlot, t, c.controlDisabledBg, c.controlDisabledBorder),
        )

        // ItemSlot (5 states + owned green)
        slotPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rSlot, t, c.slotBg, c.slotBorder),
            UiControlState.HOVER to bakeFlatBox(16, rSlot, t, c.slotHoverBg, c.slotHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(16, rSlot, t, c.slotPressedBg, c.slotBorder),
            UiControlState.SELECTED to bakeFlatBox(16, rSlot, t, c.slotSelectedBg, c.slotSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(16, rSlot, t, c.slotDisabledBg, c.controlDisabledBorder),
        )
        slotOwnedPatch = bakeFlatBox(16, rSlot, 2, c.slotBg, c.slotOwnedBorder)
        slotTradeOwnedPatch = bakeFlatBox(16, rSlot, 2, c.slotBg, c.slotSelectedBorder)

        // HP & EXP bars
        hpTrackPatch = bakeFlatBox(12, 0, t, c.hpTrackBg, c.hpTrackBorder)
        hpFillPatches = mapOf(
            HpTone.HIGH to bakeTwoToneBar(c.hpHighTop, c.hpHighBottom),
            HpTone.MID to bakeTwoToneBar(c.hpMidTop, c.hpMidBottom),
            HpTone.LOW to bakeTwoToneBar(c.hpLowTop, c.hpLowBottom),
            HpTone.DISABLED to bakeTwoToneBar(c.hpDisabledFill, c.hpDisabledFill),
        )
        expTrackPatch = bakeFlatBox(10, 0, t, c.expTrackBg, c.expTrackBorder)
        expFillPatch = bakeTwoToneBar(c.expFillTop, c.expFillBottom)

        // Tooltips (white inspection + dark HUD)
        tooltipLightPatch = bakeFlatBox(16, rCtrl, t, c.tooltipLightBg, c.tooltipLightBorder)
        tooltipDarkPatch = bakeFlatBox(16, rCtrl, t, c.tooltipDarkBg, c.tooltipDarkBorder)
        tooltipKeyBadgePatch = bakeFlatBox(12, rSlot, 0, c.tooltipDarkKeyBg, c.tooltipDarkKeyBg)
        tooltipLightPointer = bakeDownPointer(c.tooltipLightBg, c.tooltipLightBorder)
        tooltipDarkPointer = bakeDownPointer(c.tooltipDarkBg, c.tooltipDarkBorder)
        tooltipLightUpPointer = bakeUpPointer(c.tooltipLightBg, c.tooltipLightBorder)
        tooltipDarkUpPointer = bakeUpPointer(c.tooltipDarkBg, c.tooltipDarkBorder)

        // Hotbar & Party slots (8560 / 8941: soft borderless resting slots, crisp highlight on hover/select)
        hotbarEmptyPatch = bakeFlatBox(16, rCtrl, t, c.hotbarSlotEmptyBg, c.hotbarSlotEmptyBorder)
        hotbarSlotPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rCtrl, 0, c.hotbarSlotBg, c.hotbarSlotBg),
            UiControlState.HOVER to bakeFlatBox(16, rCtrl, t, c.hotbarSlotHoverBg, c.hotbarSlotActiveBorder),
            UiControlState.PRESSED to bakeFlatBox(16, rCtrl, t, c.chatInputBg, c.controlSelectedBorder),
            UiControlState.SELECTED to bakeFlatBox(16, rCtrl, t, c.hotbarSlotHoverBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(16, rCtrl, 0, c.hotbarSlotEmptyBg, c.hotbarSlotEmptyBg),
        )
        partySlotPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rCtrl, 0, c.partySlotBg, c.partySlotBg),
            UiControlState.HOVER to bakeFlatBox(16, rCtrl, 0, c.partySlotHoverBg, c.partySlotHoverBg),
            UiControlState.PRESSED to bakeFlatBox(16, rCtrl, 0, c.chatInputBg, c.chatInputBg),
            UiControlState.SELECTED to bakeFlatBox(16, rCtrl, t, c.partySlotHoverBg, c.hotbarSlotActiveBorder),
            UiControlState.DISABLED to bakeFlatBox(16, rCtrl, 0, c.partySlotBg, c.partySlotBg),
        )
        nameplatePatch = bakeFlatBox(14, rCtrl, t, c.nameplateBg, c.popupBorder)

        // Chat
        chatPanelPatch = bakeFlatBox(16, rWin, t, c.chatBg, c.chatBorder)
        chatInputPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rSlot, t, c.chatInputBg, c.chatInputBorder),
            UiControlState.HOVER to bakeFlatBox(14, rSlot, t, c.chatInputBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rSlot, t, c.chatInputBg, c.chatInputFocusBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rSlot, t, c.chatInputBg, c.chatInputFocusBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rSlot, t, c.controlDisabledBg, c.controlDisabledBorder),
        )
        chatCollapsedPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(16, rWin, t, c.hudRestBg, c.chatBorder),
            UiControlState.HOVER to bakeFlatBox(16, rWin, t, c.hudActiveBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(16, rWin, t, c.chatInputBg, c.controlSelectedBorder),
            UiControlState.SELECTED to bakeFlatBox(16, rWin, t, c.hudActiveBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(16, rWin, t, c.controlDisabledBg, c.controlDisabledBorder),
        )

        focusRingPatch = bakeHollowBox(16, t, c.controlSelectedBorder)
        settingControlPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rCtrl, t, c.settingControlBg, c.controlBorder),
            UiControlState.HOVER to bakeFlatBox(14, rCtrl, t, c.controlHoverBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rCtrl, t, c.controlPressedBg, c.controlPressedBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rCtrl, t, c.controlSelectedBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rCtrl, t, c.controlDisabledBg, c.controlDisabledBorder),
        )
        settingCheckOffPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rCtrl, t, c.settingControlOffBg, c.controlBorder),
            UiControlState.HOVER to bakeFlatBox(14, rCtrl, t, c.settingControlBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rCtrl, t, c.controlPressedBg, c.controlPressedBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rCtrl, t, c.controlSelectedBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rCtrl, t, c.controlDisabledBg, c.controlDisabledBorder),
        )
        toggleTrackOnPatch = bakeFlatBox(14, rCtrl, t, c.controlBg, c.controlBorder)
        toggleTrackOffPatch = bakeFlatBox(14, rCtrl, t, c.controlDisabledBg, c.controlBorder)
        sliderTrackPatch = bakeFlatBox(12, rSlot, t, c.windowSubPanelBg, c.controlBorder)
        sliderFillPatch = solidDrawable(c.controlSelectedBorder)

        // Ficha de Entrenador (8838)
        val tc = c.trainerCard
        trainerCardFramePatch = bakeFlatBox(18, 4, 3, tc.bodyBg, tc.outerBorder)
        trainerCardHeaderPatch = bakeTrainerCardHeader(tc)
        trainerCardNamePlatePatch = bakeBevelPlate(tc.namePlateBg, tc.namePlateBorder, tc.namePlateHighlight)
        trainerCardIssuedTabDrawable = bakeIssuedTab(tc.issuedBg, tc.issuedBorder)
        trainerCardPortraitBoxDrawable = bakeTrainerPortraitGrid(tc)
        trainerCardBadgeTrayPatch = bakeBadgeTray(tc)
        trainerCardBadgeSlotPatches = mapOf(
            UiControlState.NORMAL to bakeBevelPlate(tc.badgeSlotBg, tc.badgeSlotBorder, tc.badgeSlotHighlight),
            UiControlState.HOVER to bakeBevelPlate(tc.badgeSlotHoverBg, c.controlHoverBorder, tc.badgeSlotHighlight),
            UiControlState.PRESSED to bakeBevelPlate(tc.badgeSlotSelectedBg, c.controlSelectedBorder, tc.badgeSlotHighlight),
            UiControlState.SELECTED to bakeBevelPlate(tc.badgeSlotSelectedBg, c.controlSelectedBorder, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeBevelPlate(tc.badgeSlotBg, tc.badgeSlotBorder, tc.badgeSlotBorder),
        )

        // Inicio / Servidores / Personaje (8512, 8528, 8540)
        val pg = c.preGame
        preGameAnnouncementPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(12, 0, 0, pg.announcementBg, pg.announcementBg),
            UiControlState.HOVER to bakeFlatBox(12, 0, t, pg.announcementHoverBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(12, 0, t, c.controlPressedBg, c.controlSelectedBorder),
            UiControlState.SELECTED to bakeFlatBox(12, 0, t, pg.announcementHoverBg, c.controlSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(12, 0, 0, c.controlDisabledBg, c.controlDisabledBg),
        )
        preGameCharCardEmptyPatch = bakeFlatBox(14, rSlot, t, pg.charCardEmptyBg, c.windowInnerBorder)
        preGameCharCardPatches = mapOf(
            UiControlState.NORMAL to bakeFlatBox(14, rSlot, t, pg.charCardBg, c.windowInnerBorder),
            UiControlState.HOVER to bakeFlatBox(14, rSlot, t, pg.charCardHoverBg, c.controlHoverBorder),
            UiControlState.PRESSED to bakeFlatBox(14, rSlot, 2, pg.charCardHoverBg, c.slotSelectedBorder),
            UiControlState.SELECTED to bakeFlatBox(14, rSlot, 2, pg.charCardBg, c.slotSelectedBorder),
            UiControlState.DISABLED to bakeFlatBox(14, rSlot, t, pg.charCardEmptyBg, c.controlDisabledBorder),
        )
    }

    private fun bakeFlatBox(
        size: Int,
        cutCorner: Int,
        borderWidth: Int,
        bgColor: Color,
        borderColor: Color,
    ): NinePatchDrawable {
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()

        for (y in 0 until size) {
            for (x in 0 until size) {
                if (isOutsideCutCorner(x, y, size, size, cutCorner)) continue
                val isBorder = borderWidth > 0 && (
                    x < borderWidth || x >= size - borderWidth ||
                        y < borderWidth || y >= size - borderWidth ||
                        isBorderCutCorner(x, y, size, size, cutCorner, borderWidth)
                    )
                pm.setColor(if (isBorder) borderColor else bgColor)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        val split = (cutCorner + borderWidth + 1).coerceAtMost(size / 2 - 1)
        return NinePatchDrawable(NinePatch(tex, split, split, split, split))
    }

    private fun bakeHeaderBar(
        size: Int,
        bgColor: Color,
        topHighlight: Color,
        borderColor: Color,
    ): NinePatchDrawable {
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(bgColor)
        pm.fill()
        // Crisp 1px top structural bevel and 1px bottom separator line (matches Settings/Bag headers)
        pm.setColor(borderColor)
        pm.drawRectangle(0, 0, size, size)
        pm.setColor(topHighlight)
        pm.drawLine(1, 1, size - 2, 1)
        val tex = toNearestTexture(pm)
        return NinePatchDrawable(NinePatch(tex, 3, 3, 3, 3))
    }

    private fun bakeTopTab(
        size: Int,
        bgColor: Color,
        borderColor: Color,
        openBottom: Boolean,
    ): NinePatchDrawable {
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()

        for (y in 0 until size) {
            for (x in 0 until size) {
                val topCut = (y == 0 && (x == 0 || x == size - 1))
                if (topCut) continue
                val isBorder = y == 0 ||
                    x == 0 ||
                    x == size - 1 ||
                    (!openBottom && y == size - 1) ||
                    (y == 1 && (x == 1 || x == size - 2))
                pm.setColor(if (isBorder) borderColor else bgColor)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        return NinePatchDrawable(NinePatch(tex, 3, 3, 3, 3))
    }

    /**
     * Crisp trapezoidal top tab matching Bag screenshots 8643-8689.
     * Slanted 7px sides with 1px dark border; active tab leaves bottom open so it fuses
     * seamlessly into the #3E505E window header bar.
     */
    private fun bakeTrapezoidTab(
        bgColor: Color,
        borderColor: Color,
        topHighlight: Color?,
        openBottom: Boolean,
    ): NinePatchDrawable {
        val w = 36
        val h = 28
        val slant = 7
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()

        for (y in 0 until h) {
            val inset = ((h - 1 - y) * slant) / (h - 1)
            val left = inset
            val right = w - 1 - inset
            for (x in left..right) {
                val isTopCorner = (y == 0 && (x == left || x == right))
                if (isTopCorner) continue
                val isBottomOverlap = openBottom && y >= h - 2
                val isOuterEdge = when {
                    isBottomOverlap -> x == left || x == right
                    else -> y == 0 ||
                        x == left ||
                        x == right ||
                        (y == 1 && (x == left + 1 || x == right - 1)) ||
                        (!openBottom && y == h - 1)
                }
                val color = when {
                    isOuterEdge -> borderColor
                    topHighlight != null && y == 1 -> topHighlight
                    else -> bgColor
                }
                pm.setColor(color)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        return NinePatchDrawable(NinePatch(tex, slant + 2, slant + 2, 4, 3))
    }

    private fun bakeCornerBrackets(
        size: Int,
        arm: Int,
        thickness: Int,
        color: Color,
    ): NinePatchDrawable {
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()
        pm.setColor(color)
        // Top-left
        pm.fillRectangle(0, 0, arm, thickness)
        pm.fillRectangle(0, 0, thickness, arm)
        // Top-right
        pm.fillRectangle(size - arm, 0, arm, thickness)
        pm.fillRectangle(size - thickness, 0, thickness, arm)
        // Bottom-left
        pm.fillRectangle(0, size - thickness, arm, thickness)
        pm.fillRectangle(0, size - arm, thickness, arm)
        // Bottom-right
        pm.fillRectangle(size - arm, size - thickness, arm, thickness)
        pm.fillRectangle(size - thickness, size - arm, thickness, arm)

        val tex = toNearestTexture(pm)
        val split = (arm + 1).coerceAtMost(size / 2 - 1)
        return NinePatchDrawable(NinePatch(tex, split, split, split, split))
    }

    private fun bakeHollowBox(size: Int, thickness: Int, color: Color): NinePatchDrawable {
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()
        pm.setColor(color)
        pm.fillRectangle(0, 0, size, thickness)
        pm.fillRectangle(0, size - thickness, size, thickness)
        pm.fillRectangle(0, 0, thickness, size)
        pm.fillRectangle(size - thickness, 0, thickness, size)
        val tex = toNearestTexture(pm)
        val split = (thickness + 1).coerceAtMost(size / 2 - 1)
        return NinePatchDrawable(NinePatch(tex, split, split, split, split))
    }

    private fun bakeTwoToneBar(topHalf: Color, bottomHalf: Color): TextureRegionDrawable {
        val pm = Pixmap(2, 6, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(topHalf)
        pm.fillRectangle(0, 0, 2, 3)
        pm.setColor(bottomHalf)
        pm.fillRectangle(0, 3, 2, 3)
        val tex = toNearestTexture(pm)
        return TextureRegionDrawable(TextureRegion(tex))
    }

    private fun bakeDownPointer(fill: Color, border: Color): TextureRegionDrawable {
        val w = 11
        val h = 6
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()
        for (y in 0 until h) {
            val left = y
            val right = w - 1 - y
            if (left > right) break
            for (x in left..right) {
                val isEdge = (x == left || x == right)
                pm.setColor(if (isEdge) border else fill)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        return TextureRegionDrawable(TextureRegion(tex))
    }

    private fun bakeUpPointer(fill: Color, border: Color): TextureRegionDrawable {
        val w = 11
        val h = 6
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()
        for (y in 0 until h) {
            val invY = h - 1 - y
            val left = invY
            val right = w - 1 - invY
            if (left > right) break
            for (x in left..right) {
                val isEdge = (x == left || x == right)
                pm.setColor(if (isEdge) border else fill)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        return TextureRegionDrawable(TextureRegion(tex))
    }

    /**
     * Sober low-res pixel-art Emerald field battle backdrop (9218-9308):
     * muted misty horizon, soft ground plane, and crisp concentric grass battle ovals.
     */
    private fun bakeBattleArenaBackdrop(c: UiColors): TextureRegionDrawable {
        val w = 320
        val h = 180
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None

        val horizonY = 50
        val treelineY = 26
        val mistColor = Color(c.battleSkyTop).lerp(c.battleSkyHorizon, 0.55f)
        val distantHaze = Color(c.battleSkyTop).lerp(c.battleHudPlateDark, 0.14f)
        for (y in 0 until h) {
            val rowColor = when {
                y < treelineY -> c.battleSkyTop
                y < horizonY - 6 -> Color(c.battleSkyTop).lerp(distantHaze, (y - treelineY).toFloat() / (horizonY - 6 - treelineY))
                y < horizonY -> mistColor
                y < horizonY + 14 -> c.battleSkyHorizon
                else -> Color(c.battleSkyHorizon).lerp(c.battleGroundBg, ((y - horizonY - 14).toFloat() / (h - horizonY - 14)).coerceIn(0f, 1f))
            }
            pm.setColor(rowColor)
            pm.drawLine(0, y, w - 1, y)
        }

        // Subtle soft low-contrast distant horizon haze (no sharp castle blocks)
        pm.setColor(distantHaze)
        for (x in 0 until w) {
            val wave = ((kotlin.math.sin(x * 0.045) * 3.0 + kotlin.math.cos(x * 0.11) * 2.0)).toInt()
            val topY = (horizonY - 12 + wave).coerceIn(treelineY, horizonY - 2)
            pm.drawLine(x, topY, x, horizonY - 3)
        }

        fun drawOvalPlatform(cx: Int, cy: Int, rx: Int, ry: Int) {
            for (y in (cy - ry)..(cy + ry)) {
                if (y !in 0 until h) continue
                val dy = (y - cy).toFloat() / ry.toFloat()
                for (x in (cx - rx)..(cx + rx)) {
                    if (x !in 0 until w) continue
                    val dx = (x - cx).toFloat() / rx.toFloat()
                    val dist = dx * dx + dy * dy
                    if (dist <= 1.0f) {
                        val col = when {
                            dist < 0.50f -> c.battlePlatformInner
                            dist < 0.80f -> c.battlePlatformMid
                            else -> c.battlePlatformOuter
                        }
                        pm.setColor(col)
                        pm.drawPixel(x, y)
                    }
                }
            }
        }

        // Upper-right foe grass platform + lower-left player grass platform (matching 9218 proportions)
        drawOvalPlatform(cx = 224, cy = 84, rx = 60, ry = 14)
        drawOvalPlatform(cx = 112, cy = 152, rx = 98, ry = 28)

        val tex = toNearestTexture(pm)
        return TextureRegionDrawable(TextureRegion(tex))
    }

    /**
     * Crisp white rounded speech bubble matching dialogue references 9124, 9164-9187.
     */
    private fun bakeSpeechBubble(radius: Int, bgColor: Color, borderColor: Color): NinePatchDrawable {
        val r = radius.coerceIn(8, 28)
        val size = r * 2 + 8
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()

        val rf = r.toFloat()
        val innerR = (r - 1).toFloat()
        for (y in 0 until size) {
            for (x in 0 until size) {
                val cx = when {
                    x < r -> r.toFloat()
                    x >= size - r -> (size - 1 - r).toFloat()
                    else -> x.toFloat()
                }
                val cy = when {
                    y < r -> r.toFloat()
                    y >= size - r -> (size - 1 - r).toFloat()
                    else -> y.toFloat()
                }
                val dx = x - cx
                val dy = y - cy
                val distSq = dx * dx + dy * dy
                if (distSq <= rf * rf) {
                    val isEdge = distSq > innerR * innerR || x == 0 || x == size - 1 || y == 0 || y == size - 1
                    pm.setColor(if (isEdge) borderColor else bgColor)
                    pm.drawPixel(x, y)
                }
            }
        }
        val tex = toNearestTexture(pm)
        val split = r + 1
        return NinePatchDrawable(NinePatch(tex, split, split, split, split))
    }

    /**
     * Sharp diagonal white speech-bubble tail pointing down-left toward the speaker (9124, 9164-9187).
     */
    private fun bakeSpeechTail(fill: Color, border: Color): TextureRegionDrawable {
        val w = 72
        val h = 86
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()

        // Triangle vertices: top-left (w-28, 0), top-right (w-2, 0), bottom-tip (2, h-2)
        val topLeftX = w - 28f
        val topRightX = w - 2f
        val tipX = 2f
        val maxY = (h - 2).toFloat()

        for (y in 0 until h) {
            val t = (y.toFloat() / maxY).coerceIn(0f, 1f)
            val leftX = (topLeftX + (tipX - topLeftX) * t).toInt()
            val rightX = (topRightX + (tipX - topRightX) * t).toInt()
            if (leftX > rightX) continue
            for (x in leftX..rightX) {
                if (x !in 0 until w) continue
                val isEdge = y > 1 && (x == leftX || x == rightX)
                pm.setColor(if (isEdge) border else fill)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        return TextureRegionDrawable(TextureRegion(tex))
    }

    private fun bakeTrainerCardHeader(tc: TrainerCardColors): NinePatchDrawable {
        val w = 24
        val h = 44
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        for (y in 0 until h) {
            val col = when {
                y == 0 -> tc.namePlateHighlight
                y == h - 1 -> tc.outerBorder
                (y / 2) % 2 == 0 -> tc.headerBg
                else -> tc.headerStripe
            }
            pm.setColor(col)
            pm.drawLine(0, y, w - 1, y)
        }
        val tex = toNearestTexture(pm)
        return NinePatchDrawable(NinePatch(tex, 4, 4, 4, 4))
    }

    private fun bakeBevelPlate(bg: Color, darkEdge: Color, lightEdge: Color): NinePatchDrawable {
        val size = 16
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(bg)
        pm.fill()
        pm.setColor(darkEdge)
        pm.drawLine(0, 0, size - 1, 0)
        pm.drawLine(0, 0, 0, size - 1)
        pm.setColor(lightEdge)
        pm.drawLine(0, size - 1, size - 1, size - 1)
        pm.drawLine(size - 1, 1, size - 1, size - 1)
        val tex = toNearestTexture(pm)
        return NinePatchDrawable(NinePatch(tex, 3, 3, 3, 3))
    }

    private fun bakeIssuedTab(bg: Color, border: Color): NinePatchDrawable {
        val w = 48
        val h = 24
        val chamfer = 12
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()
        for (y in 0 until h) {
            val leftX = if (y > h - 1 - chamfer) (y - (h - 1 - chamfer)) else 0
            for (x in leftX until w) {
                val isEdge = x == leftX || y == h - 1
                pm.setColor(if (isEdge) border else bg)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        return NinePatchDrawable(NinePatch(tex, chamfer + 2, 4, 2, 2))
    }

    private fun bakeTrainerPortraitGrid(tc: TrainerCardColors): TextureRegionDrawable {
        val w = 132
        val h = 158
        val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()
        for (y in 0 until h) {
            for (x in 0 until w) {
                if (isOutsideCutCorner(x, y, w, h, 3)) continue
                val outer = x == 0 || x == w - 1 || y == 0 || y == h - 1 || isBorderCutCorner(x, y, w, h, 3, 1)
                val innerFrame = x == 1 || x == w - 2 || y == 1 || y == h - 2
                val innerShadow = x == 2 || x == w - 3 || y == 2 || y == h - 3
                val col = when {
                    outer -> tc.outerBorder
                    innerFrame -> tc.portraitBorder
                    innerShadow -> tc.outerBorder
                    (x % 8 == 0) || (y % 8 == 0) -> tc.portraitGrid
                    else -> tc.portraitBg
                }
                pm.setColor(col)
                pm.drawPixel(x, y)
            }
        }
        val tex = toNearestTexture(pm)
        return TextureRegionDrawable(TextureRegion(tex))
    }

    private fun bakeBadgeTray(tc: TrainerCardColors): NinePatchDrawable {
        val size = 16
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(tc.badgeTrayBg)
        pm.fill()
        pm.setColor(tc.badgeTrayTopLine)
        pm.drawLine(0, 0, size - 1, 0)
        pm.setColor(tc.outerBorder)
        pm.drawLine(0, size - 1, size - 1, size - 1)
        val tex = toNearestTexture(pm)
        return NinePatchDrawable(NinePatch(tex, 3, 3, 3, 3))
    }

    private fun toNearestTexture(pm: Pixmap): Texture {
        val tex = Texture(pm).apply {
            setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        }
        pm.dispose()
        activeBakedTextures += tex
        return tex
    }

    override fun dispose() {
        disposeRetiredAssets()
        activeBakedTextures.forEach { it.dispose() }
        activeBakedTextures.clear()
        icons.dispose()
        fontProvider.dispose()
        whiteTexture.dispose()
    }

    companion object {
        private fun isOutsideCutCorner(x: Int, y: Int, w: Int, h: Int, cut: Int): Boolean {
            if (cut <= 0) return false
            val dx = minOf(x, w - 1 - x)
            val dy = minOf(y, h - 1 - y)
            return dx + dy < cut
        }

        private fun isBorderCutCorner(x: Int, y: Int, w: Int, h: Int, cut: Int, bw: Int): Boolean {
            if (cut <= 0) return false
            val dx = minOf(x, w - 1 - x)
            val dy = minOf(y, h - 1 - y)
            return dx + dy < cut + bw
        }

        private fun createSolidTexture(color: Color): Texture {
            val pm = Pixmap(1, 1, Pixmap.Format.RGBA8888)
            pm.setColor(color)
            pm.fill()
            return Texture(pm).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
            }.also { pm.dispose() }
        }
    }
}
