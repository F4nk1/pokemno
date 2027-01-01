package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.graphics.g2d.Batch
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.HpTone
import com.pokemno.client.gdx.theme.ThemeEngine
import kotlin.math.abs
import kotlin.math.roundToInt

/**
 * Component 6: Compact, thick 2-tone flat HP bar (132x12px from tokens) with aligned
 * Name | PS | Bar | Readout columns across every row and resolution.
 * Thresholds: >50% green, 21..50% yellow, <=20% red, disabled muted gray.
 */
class HpBar(
    private val theme: ThemeEngine,
    currentHp: Int,
    maxHp: Int,
    private val entityName: String? = null,
    private val showNumericReadout: Boolean = true,
    private val showPrefixTag: Boolean = true,
    private val barWidth: Float = theme.tokens.sizes.hpBarWidth,
    private val barHeight: Float = theme.tokens.sizes.hpBarHeight,
    enabled: Boolean = true,
) : Table(), ThemeAware {

    private var targetCurrent: Int = currentHp.coerceAtLeast(0)
    private var max: Int = maxHp.coerceAtLeast(1)
    private var displayedFraction: Float = (targetCurrent.toFloat() / max.toFloat()).coerceIn(0f, 1f)
    private var barEnabled: Boolean = enabled

    private val nameLabel: ThemedLabel? = entityName?.let {
        ThemedLabel(it, FontRole.CAPTION, theme) { p -> if (barEnabled) p.textPrimary else p.textDisabled }.apply {
            setAlignment(Align.left)
            setEllipsis(true)
        }
    }
    private val prefixLabel = ThemedLabel("PS", FontRole.CAPTION, theme) { it.textSecondary }.apply {
        setAlignment(Align.left)
    }
    private val readoutLabel = ThemedLabel("", FontRole.STATS_MONO, theme) { it.textPrimary }.apply {
        setAlignment(Align.right)
    }
    private val barCanvas = HpCanvas()

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        left()

        if (nameLabel != null) {
            add(nameLabel).width(sz.hpNameWidth).left().padRight(sp.sm)
        }
        if (showPrefixTag) {
            add(prefixLabel).width(sz.hpPrefixWidth).left().padRight(sp.xs)
        }
        add(barCanvas).width(barWidth).height(barHeight).left()
        if (showNumericReadout) {
            add(readoutLabel).width(sz.hpReadoutWidth).padLeft(sp.sm).right()
        }

        refreshReadout()
        applyTheme(theme)
    }

    fun setHp(current: Int, maxHp: Int = max, instant: Boolean = false) {
        max = maxHp.coerceAtLeast(1)
        targetCurrent = current.coerceIn(0, max)
        val targetFraction = (targetCurrent.toFloat() / max.toFloat()).coerceIn(0f, 1f)
        if (instant || theme.reduceMotion) {
            displayedFraction = targetFraction
        }
        refreshReadout()
    }

    fun setEnabledState(enabled: Boolean) {
        barEnabled = enabled
        applyTheme(theme)
    }

    override fun act(delta: Float) {
        super.act(delta)
        val target = (targetCurrent.toFloat() / max.toFloat()).coerceIn(0f, 1f)
        if (theme.reduceMotion) {
            displayedFraction = target
        } else {
            val diff = target - displayedFraction
            if (abs(diff) > 0.002f) {
                val step = (delta * 2.2f).coerceAtMost(abs(diff))
                displayedFraction += if (diff > 0f) step else -step
            } else {
                displayedFraction = target
            }
        }
    }

    private fun currentTone(): HpTone = when {
        !barEnabled -> HpTone.DISABLED
        displayedFraction > 0.50f -> HpTone.HIGH
        displayedFraction > 0.20f -> HpTone.MID
        else -> HpTone.LOW
    }

    private fun refreshReadout() {
        val pct = (displayedFraction * 100f).roundToInt()
        readoutLabel.setText("$targetCurrent/$max ($pct%)")
    }

    override fun applyTheme(theme: ThemeEngine) {
        val c = theme.tokens.colors
        nameLabel?.style = theme.labelStyle(
            FontRole.CAPTION,
            if (barEnabled) c.textPrimary else c.textDisabled,
        )
        prefixLabel.style = theme.labelStyle(
            FontRole.CAPTION,
            if (barEnabled) c.textSecondary else c.textDisabled,
        )
        readoutLabel.style = theme.labelStyle(
            FontRole.STATS_MONO,
            if (barEnabled) c.textPrimary else c.textDisabled,
        )
        invalidateHierarchy()
    }

    private inner class HpCanvas : Table() {
        override fun draw(batch: Batch, parentAlpha: Float) {
            super.draw(batch, parentAlpha)
            val border = theme.tokens.borders.thinPx.toFloat()
            theme.hpTrackDrawable().draw(batch, x, y, width, height)
            val innerW = (width - border * 2f).coerceAtLeast(0f)
            val innerH = (height - border * 2f).coerceAtLeast(0f)
            val fillW = (innerW * displayedFraction).roundToInt().toFloat()
            if (fillW > 0f && innerH > 0f) {
                theme.hpFillDrawable(currentTone()).draw(batch, x + border, y + border, fillW, innerH)
            }
        }
    }
}

/**
 * Companion high-contrast 2-tone flat EXP bar (#84B3F2 / #4B7ED8 from Party Popover 8953),
 * sharing exact Name | EXP | Bar | % column alignment with HpBar.
 */
class ExpBar(
    private val theme: ThemeEngine,
    fraction: Float,
    private val includeNameSpacer: Boolean = false,
    private val showLabel: Boolean = true,
    private val barWidth: Float = theme.tokens.sizes.hpBarWidth,
    private val barHeight: Float = theme.tokens.sizes.expBarHeight,
) : Table(), ThemeAware {

    private var currentFraction: Float = fraction.coerceIn(0f, 1f)
    private val prefixLabel = ThemedLabel("EXP", FontRole.CAPTION, theme) { it.textSecondary }.apply {
        setAlignment(Align.left)
    }
    private val pctLabel = ThemedLabel("", FontRole.STATS_MONO, theme) { it.textSecondary }.apply {
        setAlignment(Align.right)
    }
    private val canvas = ExpCanvas()

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        left()
        if (includeNameSpacer) {
            add().width(sz.hpNameWidth).padRight(sp.sm)
        }
        if (showLabel) {
            add(prefixLabel).width(sz.hpPrefixWidth).left().padRight(sp.xs)
        }
        add(canvas).width(barWidth).height(barHeight).left()
        if (showLabel) {
            add(pctLabel).width(sz.hpReadoutWidth).padLeft(sp.sm).right()
        }
        setFraction(currentFraction)
        applyTheme(theme)
    }

    fun setFraction(fraction: Float) {
        currentFraction = fraction.coerceIn(0f, 1f)
        pctLabel.setText("${(currentFraction * 100f).roundToInt()}%")
    }

    override fun applyTheme(theme: ThemeEngine) {
        prefixLabel.applyTheme(theme)
        pctLabel.applyTheme(theme)
        invalidateHierarchy()
    }

    private inner class ExpCanvas : Table() {
        override fun draw(batch: Batch, parentAlpha: Float) {
            super.draw(batch, parentAlpha)
            val border = theme.tokens.borders.thinPx.toFloat()
            theme.expTrackDrawable().draw(batch, x, y, width, height)
            val innerW = (width - border * 2f).coerceAtLeast(0f)
            val innerH = (height - border * 2f).coerceAtLeast(0f)
            val fillW = (innerW * currentFraction).roundToInt().toFloat()
            if (fillW > 0f && innerH > 0f) {
                theme.expFillDrawable().draw(batch, x + border, y + border, fillW, innerH)
            }
        }
    }
}
