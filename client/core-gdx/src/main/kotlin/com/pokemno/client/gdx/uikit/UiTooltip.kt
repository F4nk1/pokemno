package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine

enum class UiTooltipVariant {
    /** High-contrast crisp white inspection tooltip with thin dividers (Bag 8709, Battle moves 9236, PC 9151). */
    INSPECTION_LIGHT,

    /** Compact dark HUD tooltip with optional keybind badge (Dock 8740, Hotbar 9007). */
    HUD_DARK,
}

/**
 * Component 7: Reference-accurate tooltip supporting both white inspection cards and dark HUD pills,
 * with downward pointer triangle and automatic viewport edge clamping.
 */
class UiTooltip(
    private val theme: ThemeEngine,
    private val variant: UiTooltipVariant = UiTooltipVariant.INSPECTION_LIGHT,
    private val showPointer: Boolean = true,
    private val pointerOnTop: Boolean = false,
) : Table(), ThemeAware {

    private val boxTable = Table()
    private val pointerImage = Image().apply {
        setScaling(Scaling.none)
    }

    private var titleText: String = ""
    private var keybindBadge: String? = null
    private var metadataLines: List<String> = emptyList()
    private var extraMetadataLines: List<String> = emptyList()
    private var descriptionText: String = ""

    init {
        val sz = theme.tokens.sizes
        top().center()
        if (showPointer && pointerOnTop) {
            add(pointerImage).size(sz.tooltipPointerWidth, sz.tooltipPointerHeight).center().row()
            add(boxTable)
        } else {
            add(boxTable).row()
            if (showPointer) {
                add(pointerImage).size(sz.tooltipPointerWidth, sz.tooltipPointerHeight).center()
            }
        }
        rebuildContent()
    }

    fun showInspection(
        title: String,
        metadata: List<String> = emptyList(),
        description: String = "",
        extraMetadata: List<String> = emptyList(),
    ) {
        titleText = title
        keybindBadge = null
        metadataLines = metadata
        extraMetadataLines = extraMetadata
        descriptionText = description
        rebuildContent()
        isVisible = true
        pack()
    }

    fun showHudHint(
        label: String,
        keybind: String? = null,
        subtitle: String = "",
    ) {
        titleText = label
        keybindBadge = keybind
        metadataLines = emptyList()
        extraMetadataLines = emptyList()
        descriptionText = subtitle
        rebuildContent()
        isVisible = true
        pack()
    }

    fun hideTooltip() {
        isVisible = false
    }

    fun positionAbove(anchorCenterX: Float, anchorTopY: Float, stageWidth: Float, stageHeight: Float) {
        pack()
        val margin = theme.tokens.spacing.xs
        val desiredX = anchorCenterX - width * 0.5f
        val desiredY = anchorTopY + theme.tokens.spacing.xs
        val clampedX = desiredX.coerceIn(margin, (stageWidth - width - margin).coerceAtLeast(margin))
        val clampedY = desiredY.coerceIn(margin, (stageHeight - height - margin).coerceAtLeast(margin))
        setPosition(clampedX, clampedY)
    }

    fun positionBelow(anchorCenterX: Float, anchorBottomY: Float, stageWidth: Float, stageHeight: Float) {
        pack()
        val margin = theme.tokens.spacing.xs
        val desiredX = anchorCenterX - width * 0.5f
        val desiredY = anchorBottomY - height - theme.tokens.spacing.xs
        val clampedX = desiredX.coerceIn(margin, (stageWidth - width - margin).coerceAtLeast(margin))
        val clampedY = desiredY.coerceIn(margin, (stageHeight - height - margin).coerceAtLeast(margin))
        setPosition(clampedX, clampedY)
    }

    private fun rebuildContent() {
        val c = theme.tokens.colors
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        boxTable.clearChildren()
        if (variant == UiTooltipVariant.INSPECTION_LIGHT) {
            boxTable.background = theme.tooltipLightDrawable()
            boxTable.pad(sp.md, sp.lg, sp.md, sp.lg)
            pointerImage.drawable = theme.tooltipPointerDrawable(light = true, pointUp = pointerOnTop)

            val titleLbl = Label(titleText, theme.labelStyle(FontRole.TITLE, c.tooltipLightText))
            boxTable.add(titleLbl).left().row()

            if (metadataLines.isNotEmpty()) {
                boxTable.add(Image(theme.solidDrawable(c.tooltipLightDivider)))
                    .growX().height(sz.tooltipDividerHeight).padTop(sp.xs).padBottom(sp.xs).row()
                for (line in metadataLines) {
                    val metaLbl = Label(line, theme.labelStyle(FontRole.CAPTION, c.tooltipLightMuted))
                    boxTable.add(metaLbl).left().padBottom(sp.xxs).row()
                }
            }

            if (extraMetadataLines.isNotEmpty()) {
                boxTable.add(Image(theme.solidDrawable(c.tooltipLightDivider)))
                    .growX().height(sz.tooltipDividerHeight).padTop(sp.xs).padBottom(sp.xs).row()
                for (line in extraMetadataLines) {
                    val extraLbl = Label(line, theme.labelStyle(FontRole.CAPTION, c.tooltipLightMuted))
                    boxTable.add(extraLbl).left().padBottom(sp.xxs).row()
                }
            }

            if (descriptionText.isNotEmpty()) {
                boxTable.add(Image(theme.solidDrawable(c.tooltipLightDivider)))
                    .growX().height(sz.tooltipDividerHeight).padTop(sp.xs).padBottom(sp.xs).row()
                val descLbl = Label(descriptionText, theme.labelStyle(FontRole.CAPTION, c.tooltipLightText)).apply {
                    wrap = true
                }
                boxTable.add(descLbl).width(sz.tooltipMaxWidth).left()
            }
        } else {
            boxTable.background = theme.tooltipDarkDrawable()
            boxTable.pad(sp.xs, sp.md, sp.xs, sp.md)
            pointerImage.drawable = theme.tooltipPointerDrawable(light = false, pointUp = pointerOnTop)

            val topRow = Table()
            topRow.add(Label(titleText, theme.labelStyle(FontRole.UI_BODY, c.tooltipDarkText))).left()
            if (!keybindBadge.isNullOrEmpty()) {
                val badgeTable = Table().apply {
                    background = theme.tooltipKeyBadgeDrawable()
                    pad(sp.xxs, sp.xs, sp.xxs, sp.xs)
                    add(Label(keybindBadge, theme.labelStyle(FontRole.CAPTION, c.tooltipDarkKeyText)))
                }
                topRow.add(badgeTable).padLeft(sp.sm)
            }
            boxTable.add(topRow).left().row()

            if (descriptionText.isNotEmpty()) {
                val subLbl = Label(descriptionText, theme.labelStyle(FontRole.CAPTION, c.textSecondary))
                boxTable.add(subLbl).left().padTop(sp.xxs)
            }
        }
        invalidateHierarchy()
    }

    override fun applyTheme(theme: ThemeEngine) {
        rebuildContent()
    }
}
