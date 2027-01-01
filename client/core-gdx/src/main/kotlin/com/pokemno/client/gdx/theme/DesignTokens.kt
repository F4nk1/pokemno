package com.pokemno.client.gdx.theme

import com.badlogic.gdx.graphics.Color
import com.pokemno.client.settings.ColorblindMode
import com.pokemno.client.settings.ThemePreset

/**
 * Single centralized design token table for the entire client UI.
 * Every color, spacing, border width, corner radius, and control dimension lives here.
 * UI components MUST read from DesignTokens rather than hardcoding literals.
 */
data class DesignTokens(
    val colors: UiColors,
    val spacing: UiSpacing = UiSpacing(),
    val sizes: UiSizes = UiSizes(),
    val borders: UiBorders = UiBorders(),
) {
    companion object {
        fun forPreset(
            preset: ThemePreset,
            highContrastFocus: Boolean,
            colorblindMode: ColorblindMode,
        ): DesignTokens {
            val baseColors = when (preset) {
                ThemePreset.DARK -> darkReferenceColors()
                ThemePreset.LIGHT -> lightSoberColors()
                ThemePreset.EMERALD_CLASSIC -> emeraldClassicColors()
                ThemePreset.HIGH_CONTRAST -> highContrastSoberColors()
            }

            val focusAdjusted = if (highContrastFocus) {
                baseColors.copy(
                    controlSelectedBorder = hex("F0BF4D"),
                    slotSelectedBorder = hex("F0BF4D"),
                    battleSelectedCorner = hex("F0BF4D"),
                )
            } else {
                baseColors
            }

            return DesignTokens(colors = focusAdjusted.withColorblindMode(colorblindMode))
        }

        /**
         * Authoritative sober slate/charcoal palette sampled directly from the 67 reference
         * screenshots in Pictures/ (zero neon, zero cyberpunk glow, zero decorative gradients).
         * Tuned for high legibility on small text, disabled controls, EXP bar, and unified tooltips.
         */
        private fun darkReferenceColors(): UiColors = UiColors(
            // World backdrop & crisp Emerald overworld preview terrain palette
            worldBackdrop = hex("1B2026"),
            worldGridEven = hex("242A32"),
            worldGridOdd = hex("293038"),
            overworldGrassLight = hex("C6D3B3"),
            overworldGrassDark = hex("B4C4A0"),
            overworldTallGrass = hex("69987B"),
            overworldTallGrassDark = hex("3E6454"),
            overworldPath = hex("DED2A6"),
            overworldTreeDark = hex("2F555E"),
            overworldTreeMid = hex("49878A"),
            overworldTreeLight = hex("78B6B4"),
            modalScrim = Color(0f, 0f, 0f, 0.56f),

            // Familia A — Classic draggable windows (Settings, Bag, Pokedex, PC Box, Login)
            windowHeaderBg = hex("3E505E"),
            windowHeaderTopLine = hex("4B6274"),
            windowHeaderText = hex("F4F6F9"),
            windowCloseGlyph = hex("14181D"),
            windowCloseHoverBg = hex("4E6678"),
            windowClosePressedBg = hex("33434F"),
            windowBodyBg = hex("3A3F42"),
            windowSubPanelBg = hex("303538"),
            windowBorder = hex("1C2023"),
            windowInnerBorder = hex("272C30"),
            labelCellBg = hex("405564"),
            labelCellBorder = hex("283640"),

            // Familia B — Floating HUD, Popups, Dock, Main Menu (Esc 9025/9030)
            hudRestBg = hex("161A24", 0.44f),
            hudRestBorder = hex("0E1118", 0.42f),
            hudActiveBg = hex("1C202C", 0.94f),
            escMenuBg = hex("1F2433", 0.98f),
            escMenuBorder = hex("384156"),
            escMenuTileBg = hex("2A2E3C"),
            escMenuTileHoverBg = hex("373E52"),
            escMenuTilePressedBg = hex("222633"),
            escMenuDangerBg = hex("352A37"),
            escMenuDangerHoverBg = hex("473543"),
            escMenuDangerPressedBg = hex("2A202C"),
            escMenuHeaderBtnBg = hex("31374D"),
            escMenuHeaderBtnHoverBg = hex("3D4661"),
            escMenuHeaderBtnPressedBg = hex("262B3D"),
            escMenuBadgeBg = hex("31374D"),
            partyPopoverBg = hex("1F2333", 0.97f),
            partyPopoverBorder = hex("384156"),
            partySpriteBoxBg = hex("161924"),
            partyStatPlusGreen = hex("79C77A"),
            partyStatMinusRed = hex("EE7E76"),
            partyHintPillBorder = hex("59637A"),
            hudTextShadow = hex("101318", 0.92f),
            hudSunGold = hex("F2C84B"),
            hudCoinGold = hex("E8BE48"),
            hudPawGold = hex("F0BF4D"),
            hudHeldItemGreen = hex("67BD52"),
            hotbarSlotBg = hex("242938", 0.46f),
            hotbarSlotEmptyBg = hex("141820", 0.36f),
            hotbarSlotEmptyBorder = hex("566278", 0.45f),
            hotbarSlotHoverBg = hex("3B4357", 0.90f),
            hotbarSlotActiveBorder = hex("96A5BD"),
            partySlotBg = Color(0f, 0f, 0f, 0f),
            partySlotHoverBg = hex("343C4E", 0.72f),
            nameplateBg = hex("1A1E28", 0.88f),
            popupBg = hex("252937", 0.98f),
            popupBorder = hex("3F495C"),
            popupHeaderText = hex("AEB7C8"),
            popupDivider = hex("3B4357"),
            dockBg = hex("21232B", 0.95f),
            dockBorder = hex("3A4150"),
            dockIconTint = hex("CBD2DF"),
            dockActiveBg = hex("454D67"),

            // Standard utilitarian buttons & inputs (5 explicit states)
            controlBg = hex("596066"),
            controlHoverBg = hex("687078"),
            controlPressedBg = hex("484E54"),
            controlSelectedBg = hex("465B6C"),
            controlDisabledBg = hex("2F3438"),
            controlBorder = hex("22272B"),
            controlHoverBorder = hex("8B959E"),
            controlPressedBorder = hex("1B1F23"),
            controlSelectedBorder = hex("5B9BD5"),
            controlDisabledBorder = hex("43494F"),

            // Danger / Exit muted coral buttons (never neon red)
            dangerBg = hex("54383B"),
            dangerHoverBg = hex("664347"),
            dangerPressedBg = hex("442D30"),
            dangerSelectedBg = hex("603E42"),
            dangerText = hex("F29890"),

            // Menu popup rows (warm amber/gold highlight from 8881 / 9347)
            menuRowBg = Color(0f, 0f, 0f, 0f),
            menuRowHoverBg = hex("F0BF4D"),
            menuRowPressedBg = hex("D5A63B"),
            menuRowSelectedBg = hex("F0BF4D"),
            menuRowHoverText = hex("14171F"),

            // Battle 2x2 buttons (unified translucent dark slate + crisp 1px amber-gold corners from 9285)
            battleBtnBg = hex("2D333B", 0.88f),
            battleBtnHoverBg = hex("3A424C", 0.94f),
            battleBtnPressedBg = hex("242930", 0.96f),
            battleBtnSelectedBg = hex("38414C", 0.95f),
            battleBtnBorder = hex("5D6875"),
            battleSelectedCorner = hex("F0BF4D"),

            // Tabs (Bag trapezoid / Settings sidebar / Chat flat)
            tabInactiveBg = hex("2B3034"),
            tabHoverBg = hex("37444E"),
            tabPressedBg = hex("313C45"),
            tabActiveBg = hex("3E505E"),
            tabDisabledBg = hex("2B3034"),
            bagSearchBg = hex("344451"),
            bagSearchBorder = hex("20282F"),
            bagSearchFocusBorder = hex("7AAEDB"),
            sidebarTabIndicator = hex("FDFDFD"),
            chatTabActiveBg = hex("3B4658"),
            chatTabHoverBg = hex("2D3545"),
            chatTabInactiveBg = hex("1B202A"),

            // List rows & scrollbar
            listBg = hex("2E3336"),
            listRowBg = hex("383D41"),
            listRowAltBg = hex("34393D"),
            listRowHoverBg = hex("464F57"),
            listRowPressedBg = hex("2D3236"),
            listRowSelectedBg = hex("415667"),
            scrollbarTrack = hex("24282C"),
            scrollbarThumb = hex("E8ECF0"),

            // Item slots (Bag / PC Box / Hotbar)
            slotBg = hex("3A3F44"),
            slotHoverBg = hex("485058"),
            slotPressedBg = hex("2E3338"),
            slotSelectedBg = hex("3E5162"),
            slotDisabledBg = hex("2C3135"),
            slotBorder = hex("23272B"),
            slotHoverBorder = hex("909CA8"),
            slotSelectedBorder = hex("5CB0FD"),
            slotOwnedBorder = hex("77C64F"),
            slotQtyShadow = hex("121518"),
            slotDisabledIconTint = hex("B4BDC7", 0.72f),

            // HP & EXP bars (crisp 2-tone flat bars from 9229 & 8953)
            hpTrackBg = hex("23272B"),
            hpTrackBorder = hex("14171A"),
            hpHighTop = hex("82CE8C"),
            hpHighBottom = hex("388442"),
            hpMidTop = hex("F0CB51"),
            hpMidBottom = hex("BF9220"),
            hpLowTop = hex("E66A5A"),
            hpLowBottom = hex("B5382C"),
            hpDisabledFill = hex("5C636B"),
            expTrackBg = hex("1E232B"),
            expTrackBorder = hex("4A5564"),
            expFillTop = hex("84B3F2"),
            expFillBottom = hex("4B7ED8"),

            // Tooltips (unified slate border language: Light inspection 8709/9236 + Dark HUD 8740)
            tooltipLightBg = hex("F4F6F8"),
            tooltipLightBorder = hex("3E505E"),
            tooltipLightText = hex("22272D"),
            tooltipLightMuted = hex("454F59"),
            tooltipLightDivider = hex("C4CCD4"),
            tooltipDarkBg = hex("232834", 0.97f),
            tooltipDarkBorder = hex("4A586B"),
            tooltipDarkText = hex("F4F6F9"),
            tooltipDarkKeyBg = hex("394457"),
            tooltipDarkKeyText = hex("EDF1F7"),

            // Chat panel (8594: white prefix + cream/sky-blue body + sky-blue links)
            chatBg = hex("1B1F2A", 0.92f),
            chatBorder = hex("3B4352"),
            chatInputBg = hex("12161E"),
            chatInputBorder = hex("353D4D"),
            chatInputFocusBorder = hex("5B9BD5"),
            chatPrefixText = hex("F2F5FA"),
            chatChannelLocal = hex("E6D39A"),
            chatChannelGlobal = hex("E0D2A2"),
            chatChannelTrade = hex("F0D384"),
            chatChannelWhisper = hex("D5B4E6"),
            chatChannelSystem = hex("8CBBEF"),
            chatChannelBattle = hex("96C4E8"),
            chatLinkText = hex("9CC9F5"),

            // Typography & icons (high readability on small & disabled labels)
            textPrimary = hex("F4F6F9"),
            textSecondary = hex("CFD6E0"),
            textMuted = hex("B2BAC6"),
            textDisabled = hex("9BA4B0"),
            checkGreen = hex("73B921"),
            warningAmber = hex("F0BF4D"),
            iconTintDefault = hex("DCE1E8"),
            iconTintMuted = hex("A7B0BC"),
        )

        private fun lightSoberColors(): UiColors = darkReferenceColors().copy(
            worldBackdrop = hex("D8DEE4"),
            worldGridEven = hex("CFD6DD"),
            worldGridOdd = hex("C6CED6"),
            windowHeaderBg = hex("496173"),
            windowHeaderTopLine = hex("587387"),
            windowBodyBg = hex("E5E8EB"),
            windowSubPanelBg = hex("D8DDE2"),
            windowBorder = hex("8D969E"),
            windowInnerBorder = hex("B8C0C7"),
            labelCellBg = hex("526B7D"),
            controlBg = hex("CDD3D9"),
            controlHoverBg = hex("C0C8D0"),
            controlPressedBg = hex("B2BBC4"),
            controlSelectedBg = hex("B8CEE0"),
            controlDisabledBg = hex("DCE0E4"),
            controlBorder = hex("8C969F"),
            listBg = hex("DDE1E5"),
            listRowBg = hex("E6E9EC"),
            listRowAltBg = hex("DFE3E7"),
            listRowHoverBg = hex("CFD8E0"),
            listRowPressedBg = hex("C3CDD6"),
            listRowSelectedBg = hex("B8CEE0"),
            scrollbarThumb = hex("5A646E"),
            slotBg = hex("D5DBE0"),
            slotHoverBg = hex("C6CFD7"),
            slotPressedBg = hex("B8C2CB"),
            slotSelectedBg = hex("BDD2E3"),
            slotDisabledBg = hex("E0E4E8"),
            slotBorder = hex("96A0A8"),
            textPrimary = hex("1D2228"),
            textSecondary = hex("3E4750"),
            textMuted = hex("55606B"),
            textDisabled = hex("75808C"),
            iconTintDefault = hex("2E353D"),
            iconTintMuted = hex("5B6570"),
        )

        private fun emeraldClassicColors(): UiColors = darkReferenceColors().copy(
            windowHeaderBg = hex("34584C"),
            windowHeaderTopLine = hex("3F695B"),
            tabActiveBg = hex("3A6255"),
            labelCellBg = hex("395E52"),
            controlSelectedBg = hex("3C6155"),
            controlSelectedBorder = hex("66B896"),
            listRowSelectedBg = hex("3B5E53"),
            slotSelectedBorder = hex("66B896"),
        )

        private fun highContrastSoberColors(): UiColors = darkReferenceColors().copy(
            windowHeaderBg = hex("2B3B48"),
            windowBodyBg = hex("171A1D"),
            windowSubPanelBg = hex("121518"),
            windowBorder = hex("D8DEE4"),
            controlBg = hex("2B3036"),
            controlHoverBg = hex("3C434B"),
            controlSelectedBorder = hex("F0BF4D"),
            slotSelectedBorder = hex("F0BF4D"),
            textPrimary = hex("FFFFFF"),
            textSecondary = hex("E4E9F0"),
            textMuted = hex("C8D0DC"),
            textDisabled = hex("A4AEBA"),
        )

        fun hex(rgb: String, alpha: Float = 1f): Color {
            val clean = rgb.removePrefix("#")
            val r = clean.substring(0, 2).toInt(16) / 255f
            val g = clean.substring(2, 4).toInt(16) / 255f
            val b = clean.substring(4, 6).toInt(16) / 255f
            return Color(r, g, b, alpha)
        }

        internal fun remapColorblind(c: Color, mode: ColorblindMode): Color = when (mode) {
            ColorblindMode.NONE -> Color(c)
            ColorblindMode.PROTANOPIA -> Color(
                (0.567f * c.r + 0.433f * c.g).coerceIn(0f, 1f),
                (0.558f * c.r + 0.442f * c.g).coerceIn(0f, 1f),
                (0.242f * c.g + 0.758f * c.b).coerceIn(0f, 1f),
                c.a,
            )
            ColorblindMode.DEUTERANOPIA -> Color(
                (0.625f * c.r + 0.375f * c.g).coerceIn(0f, 1f),
                (0.700f * c.r + 0.300f * c.g).coerceIn(0f, 1f),
                (0.300f * c.g + 0.700f * c.b).coerceIn(0f, 1f),
                c.a,
            )
            ColorblindMode.TRITANOPIA -> Color(
                (0.950f * c.r + 0.050f * c.g).coerceIn(0f, 1f),
                (0.433f * c.g + 0.567f * c.b).coerceIn(0f, 1f),
                (0.475f * c.g + 0.525f * c.b).coerceIn(0f, 1f),
                c.a,
            )
        }
    }
}

data class UiColors(
    val worldBackdrop: Color,
    val worldGridEven: Color,
    val worldGridOdd: Color,
    val overworldGrassLight: Color,
    val overworldGrassDark: Color,
    val overworldTallGrass: Color,
    val overworldTallGrassDark: Color,
    val overworldPath: Color,
    val overworldTreeDark: Color,
    val overworldTreeMid: Color,
    val overworldTreeLight: Color,
    val modalScrim: Color,

    val windowHeaderBg: Color,
    val windowHeaderTopLine: Color,
    val windowHeaderText: Color,
    val windowCloseGlyph: Color,
    val windowCloseHoverBg: Color,
    val windowClosePressedBg: Color,
    val windowBodyBg: Color,
    val windowSubPanelBg: Color,
    val windowBorder: Color,
    val windowInnerBorder: Color,
    val labelCellBg: Color,
    val labelCellBorder: Color,

    val hudRestBg: Color,
    val hudRestBorder: Color,
    val hudActiveBg: Color,
    val escMenuBg: Color,
    val escMenuBorder: Color,
    val escMenuTileBg: Color,
    val escMenuTileHoverBg: Color,
    val escMenuTilePressedBg: Color,
    val escMenuDangerBg: Color,
    val escMenuDangerHoverBg: Color,
    val escMenuDangerPressedBg: Color,
    val escMenuHeaderBtnBg: Color,
    val escMenuHeaderBtnHoverBg: Color,
    val escMenuHeaderBtnPressedBg: Color,
    val escMenuBadgeBg: Color,
    val partyPopoverBg: Color,
    val partyPopoverBorder: Color,
    val partySpriteBoxBg: Color,
    val partyStatPlusGreen: Color,
    val partyStatMinusRed: Color,
    val partyHintPillBorder: Color,
    val hudTextShadow: Color,
    val hudSunGold: Color,
    val hudCoinGold: Color,
    val hudPawGold: Color,
    val hudHeldItemGreen: Color,
    val hotbarSlotBg: Color,
    val hotbarSlotEmptyBg: Color,
    val hotbarSlotEmptyBorder: Color,
    val hotbarSlotHoverBg: Color,
    val hotbarSlotActiveBorder: Color,
    val partySlotBg: Color,
    val partySlotHoverBg: Color,
    val nameplateBg: Color,
    val popupBg: Color,
    val popupBorder: Color,
    val popupHeaderText: Color,
    val popupDivider: Color,
    val dockBg: Color,
    val dockBorder: Color,
    val dockIconTint: Color,
    val dockActiveBg: Color,

    val controlBg: Color,
    val controlHoverBg: Color,
    val controlPressedBg: Color,
    val controlSelectedBg: Color,
    val controlDisabledBg: Color,
    val controlBorder: Color,
    val controlHoverBorder: Color,
    val controlPressedBorder: Color,
    val controlSelectedBorder: Color,
    val controlDisabledBorder: Color,

    val dangerBg: Color,
    val dangerHoverBg: Color,
    val dangerPressedBg: Color,
    val dangerSelectedBg: Color,
    val dangerText: Color,

    val menuRowBg: Color,
    val menuRowHoverBg: Color,
    val menuRowPressedBg: Color,
    val menuRowSelectedBg: Color,
    val menuRowHoverText: Color,

    val battleBtnBg: Color,
    val battleBtnHoverBg: Color,
    val battleBtnPressedBg: Color,
    val battleBtnSelectedBg: Color,
    val battleBtnBorder: Color,
    val battleSelectedCorner: Color,

    val tabInactiveBg: Color,
    val tabHoverBg: Color,
    val tabPressedBg: Color,
    val tabActiveBg: Color,
    val tabDisabledBg: Color,
    val bagSearchBg: Color,
    val bagSearchBorder: Color,
    val bagSearchFocusBorder: Color,
    val sidebarTabIndicator: Color,
    val chatTabActiveBg: Color,
    val chatTabHoverBg: Color,
    val chatTabInactiveBg: Color,

    val listBg: Color,
    val listRowBg: Color,
    val listRowAltBg: Color,
    val listRowHoverBg: Color,
    val listRowPressedBg: Color,
    val listRowSelectedBg: Color,
    val scrollbarTrack: Color,
    val scrollbarThumb: Color,

    val slotBg: Color,
    val slotHoverBg: Color,
    val slotPressedBg: Color,
    val slotSelectedBg: Color,
    val slotDisabledBg: Color,
    val slotBorder: Color,
    val slotHoverBorder: Color,
    val slotSelectedBorder: Color,
    val slotOwnedBorder: Color,
    val slotQtyShadow: Color,
    val slotDisabledIconTint: Color,

    val hpTrackBg: Color,
    val hpTrackBorder: Color,
    val hpHighTop: Color,
    val hpHighBottom: Color,
    val hpMidTop: Color,
    val hpMidBottom: Color,
    val hpLowTop: Color,
    val hpLowBottom: Color,
    val hpDisabledFill: Color,
    val expTrackBg: Color,
    val expTrackBorder: Color,
    val expFillTop: Color,
    val expFillBottom: Color,

    val tooltipLightBg: Color,
    val tooltipLightBorder: Color,
    val tooltipLightText: Color,
    val tooltipLightMuted: Color,
    val tooltipLightDivider: Color,
    val tooltipDarkBg: Color,
    val tooltipDarkBorder: Color,
    val tooltipDarkText: Color,
    val tooltipDarkKeyBg: Color,
    val tooltipDarkKeyText: Color,

    val chatBg: Color,
    val chatBorder: Color,
    val chatInputBg: Color,
    val chatInputBorder: Color,
    val chatInputFocusBorder: Color,
    val chatPrefixText: Color,
    val chatChannelLocal: Color,
    val chatChannelGlobal: Color,
    val chatChannelTrade: Color,
    val chatChannelWhisper: Color,
    val chatChannelSystem: Color,
    val chatChannelBattle: Color,
    val chatLinkText: Color,

    val textPrimary: Color,
    val textSecondary: Color,
    val textMuted: Color,
    val textDisabled: Color,
    val checkGreen: Color,
    val warningAmber: Color,
    val iconTintDefault: Color,
    val iconTintMuted: Color,
) {
    fun withColorblindMode(mode: ColorblindMode): UiColors {
        if (mode == ColorblindMode.NONE) return this
        return copy(
            controlSelectedBorder = DesignTokens.remapColorblind(controlSelectedBorder, mode),
            slotSelectedBorder = DesignTokens.remapColorblind(slotSelectedBorder, mode),
            slotOwnedBorder = DesignTokens.remapColorblind(slotOwnedBorder, mode),
            hpHighTop = DesignTokens.remapColorblind(hpHighTop, mode),
            hpHighBottom = DesignTokens.remapColorblind(hpHighBottom, mode),
            hpMidTop = DesignTokens.remapColorblind(hpMidTop, mode),
            hpMidBottom = DesignTokens.remapColorblind(hpMidBottom, mode),
            hpLowTop = DesignTokens.remapColorblind(hpLowTop, mode),
            hpLowBottom = DesignTokens.remapColorblind(hpLowBottom, mode),
            checkGreen = DesignTokens.remapColorblind(checkGreen, mode),
            dangerText = DesignTokens.remapColorblind(dangerText, mode),
        )
    }
}

data class UiSpacing(
    val none: Float = 0f,
    val xxs: Float = 2f,
    val xs: Float = 4f,
    val sm: Float = 6f,
    val md: Float = 8f,
    val lg: Float = 12f,
    val xl: Float = 16f,
)

data class UiSizes(
    val windowTitleHeight: Float = 28f,
    val windowCloseSize: Float = 20f,
    val windowMinWidth: Float = 220f,
    val windowMinHeight: Float = 120f,
    val narrowWindowWidth: Float = 264f,

    val buttonHeightDesktop: Float = 26f,
    val buttonHeightMobile: Float = 42f,
    val buttonMinWidth: Float = 56f,
    val menuRowHeightDesktop: Float = 26f,
    val menuRowHeightMobile: Float = 38f,
    val battleButtonWidth: Float = 152f,
    val battleButtonHeight: Float = 40f,
    val iconButtonSize: Float = 24f,

    val tabHeight: Float = 24f,
    val tabMinWidth: Float = 46f,
    val sidebarTabWidth: Float = 100f,
    val sidebarTabHeight: Float = 20f,
    val sidebarIndicatorWidth: Float = 3f,
    val sidebarIndicatorHeight: Float = 13f,

    val listRowHeightDesktop: Float = 24f,
    val listRowHeightMobile: Float = 40f,
    val listQtyColWidth: Float = 34f,
    val scrollbarWidth: Float = 4f,

    // Taller ItemSlot (48x52) with dedicated sprite zone (32px) and quantity strip (16px) — zero overlap!
    val itemSlotWidth: Float = 48f,
    val itemSlotHeight: Float = 52f,
    val itemSlotSpriteAreaHeight: Float = 32f,
    val itemSlotQtyAreaHeight: Float = 16f,
    val itemIconSize: Float = 24f,

    // Compact, thicker, column-aligned HP & EXP bars
    val hpNameWidth: Float = 72f,
    val hpPrefixWidth: Float = 26f,
    val hpBarWidth: Float = 132f,
    val hpBarHeight: Float = 12f,
    val hpReadoutWidth: Float = 94f,
    val expBarHeight: Float = 7f,

    val tooltipMaxWidth: Float = 226f,
    val tooltipPointerWidth: Float = 10f,
    val tooltipPointerHeight: Float = 6f,
    val tooltipDividerHeight: Float = 1f,

    val chatWidth: Float = 454f,
    val chatHeight: Float = 192f,
    val chatCollapsedSize: Float = 32f,
    val chatInputHeight: Float = 24f,
    val chatChannelBtnWidth: Float = 74f,
    val chatActionBtnWidth: Float = 62f,

    val iconXs: Float = 10f,
    val iconSm: Float = 12f,
    val iconMd: Float = 16f,
    val iconLg: Float = 24f,

    val dialogueHeight: Float = 116f,
    val hotbarSlotSize: Float = 40f,
    val hotbarPagerWidth: Float = 22f,
    val partyBarWidth: Float = 54f,
    val partySlotHeight: Float = 48f,
    val partySpriteSize: Float = 32f,
    val partyHpBarWidth: Float = 40f,
    val partyHpBarHeight: Float = 5f,
    val dockIconBtnSize: Float = 30f,
    val dockDividerWidth: Float = 1f,
    val dockDividerHeight: Float = 16f,
    val dockPopupWidth: Float = 198f,
    val hudLocationMaxWidth: Float = 260f,
    val escMenuMaxWidth: Float = 860f,
    val escMenuColGap: Float = 12f,
    val escMenuTileHeight: Float = 32f,
    val escMenuHeaderBtnHeight: Float = 30f,
    val confirmDialogWidth: Float = 360f,
    val partyPopoverWidth: Float = 278f,
    val partyPopoverSpriteBoxSize: Float = 44f,
    val partyPopoverItemBoxSize: Float = 36f,
    val partyPopoverBarWidth: Float = 132f,
    val partyPopoverBarHeight: Float = 8f,
    val partyTypeBadgeWidth: Float = 32f,
    val partyTypeBadgeHeight: Float = 16f,
    val statusBadgeWidth: Float = 24f,
    val statusBadgeHeight: Float = 8f,
    val statusBadgeDisplayWidth: Float = 48f,
    val statusBadgeDisplayHeight: Float = 16f,
    val bagWindowWidth: Float = 626f,
    val bagWindowHeight: Float = 446f,
    val bagWindowMinWidth: Float = 420f,
    val bagWindowMinHeight: Float = 300f,
    val bagTabWidth: Float = 68f,
    val bagTabHeight: Float = 30f,
    val bagSearchWidth: Float = 196f,
    val bagSearchHeight: Float = 22f,
    val bagTmRowHeight: Float = 34f,
    val bagContextMenuWidth: Float = 216f,
    val mobileDpadSize: Float = 144f,
    val mobileActionBtnSize: Float = 54f,
    val mobileMenuBtnWidth: Float = 116f,
    val mobileMenuBtnHeight: Float = 40f,
)

data class UiBorders(
    val thinPx: Int = 1,
    val focusPx: Int = 1,
    val cornerRadiusWindow: Int = 2,
    val cornerRadiusControl: Int = 2,
    val cornerRadiusSlot: Int = 1,
    val cornerRadiusNone: Int = 0,
    val cornerBracketLengthPx: Int = 6,
    val cornerBracketThicknessPx: Int = 1,
)
