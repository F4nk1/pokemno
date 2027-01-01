package com.pokemno.client.gdx.screens

import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.ExpBar
import com.pokemno.client.gdx.uikit.HpBar
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemedLabel
import kotlin.math.roundToInt

data class PartyMoveView(
    val typeKey: String,
    val nameEs: String,
    val currentPp: Int,
    val maxPp: Int,
)

data class PartyMemberView(
    val speciesKey: String,
    val name: String,
    val level: Int,
    val currentHp: Int,
    val maxHp: Int,
    val expFraction: Float,
    val statusKey: String? = null,
    val moves: List<PartyMoveView> = emptyList(),
    val natureEs: String = "Seria",
    val naturePlusStat: String? = null,
    val natureMinusStat: String? = null,
    val heldItemKey: String? = null,
    val heldItemNameEs: String? = null,
    val isFollower: Boolean = false,
) {
    val hasHeldItem: Boolean get() = heldItemKey != null && heldItemNameEs != null
}

/**
 * Fase 3 — Pantalla 3: Popover detallado de miembro del equipo.
 * Replica fielmente las capturas 8953 y 8959 usando exclusivamente DesignTokens,
 * HpBar, ExpBar y los iconos reales pixel-art de PBH (sprites 32x32, tipos 32x16 y estados 24x8@2x).
 */
class PartyHoverPopover(
    private val theme: ThemeEngine,
) : Table(), ThemeAware {

    private var boundMember: PartyMemberView? = null

    init {
        isVisible = false
        top().left()
        applyTheme(theme)
    }

    fun showFor(
        member: PartyMemberView,
        anchorLeftX: Float,
        anchorCenterY: Float,
        stageWidth: Float,
        stageHeight: Float,
        maxTopY: Float = stageHeight,
    ) {
        boundMember = member
        rebuildContent(member)
        pack()
        isVisible = true

        val sp = theme.tokens.spacing
        val desiredX = (anchorLeftX - width - sp.md)
            .coerceIn(sp.md, (stageWidth - width - sp.md).coerceAtLeast(sp.md))
        val topLimit = (maxTopY - height).coerceAtLeast(sp.md)
        val desiredY = (anchorCenterY - height * 0.5f)
            .coerceIn(sp.md, topLimit)
        setPosition(desiredX, desiredY)
        toFront()
    }

    fun hidePopover() {
        isVisible = false
    }

    private fun rebuildContent(mon: PartyMemberView) {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        clearChildren()
        background = theme.partyPopoverDrawable()
        pad(sp.lg)

        // 1. Header: Inset 44x44 sprite box + Name + PBH Status badge + Lv.
        val spriteBox = Table().apply {
            background = theme.partySpriteBoxDrawable()
            center()
            val spriteDrawable = theme.icons.pokemonDrawable(mon.speciesKey)
                ?: theme.icons.drawable(UiIcon.POKEBALL, c.iconTintDefault)
            add(Image(spriteDrawable).apply { setScaling(Scaling.none) })
                .size(sz.partySpriteSize, sz.partySpriteSize)
        }

        val nameRow = Table().apply {
            left()
            val nameLbl = Label(mon.name, theme.labelStyle(FontRole.TITLE, c.textPrimary)).apply {
                setEllipsis(true)
            }
            add(nameLbl).left().growX().minWidth(0f).prefWidth(0f).padRight(sp.xs)
            val statusDrawable = mon.statusKey?.let { theme.icons.statusDrawable(it) }
            if (statusDrawable != null) {
                add(Image(statusDrawable).apply { setScaling(Scaling.stretch) })
                    .size(sz.statusBadgeDisplayWidth, sz.statusBadgeDisplayHeight).right()
            }
        }

        val headerRight = Table().apply {
            left()
            add(nameRow).growX().minWidth(0f).left().padBottom(sp.xxs).row()
            add(Label("Nv. ${mon.level}", theme.labelStyle(FontRole.CAPTION, c.textSecondary))).left()
        }

        val headerTable = Table().apply {
            left()
            add(spriteBox).size(sz.partyPopoverSpriteBoxSize, sz.partyPopoverSpriteBoxSize).padRight(sp.md)
            add(headerRight).growX().minWidth(0f).left()
        }
        add(headerTable).width(sz.partyPopoverWidth - sp.lg * 2f).padBottom(sp.md).row()

        // 2. HP & EXP bars (8953 / 8959)
        val hpBar = HpBar(
            theme = theme,
            currentHp = mon.currentHp,
            maxHp = mon.maxHp,
            showNumericReadout = false,
            showPrefixTag = false,
            barWidth = sz.partyPopoverBarWidth,
            barHeight = sz.partyPopoverBarHeight,
            enabled = mon.currentHp > 0,
        )
        val expBar = ExpBar(
            theme = theme,
            fraction = mon.expFraction,
            includeNameSpacer = false,
            showLabel = false,
            barWidth = sz.partyPopoverBarWidth,
            barHeight = sz.expBarHeight,
        )

        val barsTable = Table().apply {
            left()
            add(Label("PS", theme.labelStyle(FontRole.CAPTION, c.textMuted))).width(sz.hpPrefixWidth).left().padRight(sp.xs)
            add(hpBar).left().padRight(sp.sm)
            add(Label("${mon.currentHp} / ${mon.maxHp}", theme.labelStyle(FontRole.STATS_MONO, c.textPrimary)).apply {
                setAlignment(Align.right)
            }).growX().right().row()

            add(Label("EXP", theme.labelStyle(FontRole.CAPTION, c.textMuted))).width(sz.hpPrefixWidth).left().padRight(sp.xs).padTop(sp.xs)
            add(expBar).left().padRight(sp.sm).padTop(sp.xs)
            add(Label("${(mon.expFraction * 100f).roundToInt()}%", theme.labelStyle(FontRole.STATS_MONO, c.textPrimary)).apply {
                setAlignment(Align.right)
            }).growX().right().padTop(sp.xs)
        }
        add(barsTable).growX().padBottom(sp.md).row()

        addDivider()

        // 3. MOVIMIENTOS | PP (with real 32x16 PBH Spanish type badges at 1:1 Nearest scale!)
        val movesHeader = Table().apply {
            add(Label("MOVIMIENTOS", theme.labelStyle(FontRole.CAPTION, c.textMuted))).left().expandX()
            add(Label("PP", theme.labelStyle(FontRole.CAPTION, c.textMuted))).right()
        }
        add(movesHeader).growX().padBottom(sp.xs).row()

        if (mon.moves.isEmpty()) {
            add(Label("Sin movimientos conocidos.", theme.labelStyle(FontRole.CAPTION, c.textMuted)))
                .left().padBottom(sp.md).row()
        } else {
            val movesTable = Table().apply { left() }
            for (move in mon.moves.take(4)) {
                val badgeDrawable = theme.icons.typeDrawable(move.typeKey)
                val moveRow = Table().apply {
                    left()
                    if (badgeDrawable != null) {
                        add(Image(badgeDrawable).apply { setScaling(Scaling.none) })
                            .size(sz.partyTypeBadgeWidth, sz.partyTypeBadgeHeight).padRight(sp.sm)
                    } else {
                        add(Label(move.typeKey.uppercase(), theme.labelStyle(FontRole.CAPTION, c.textSecondary)))
                            .width(sz.partyTypeBadgeWidth).padRight(sp.sm)
                    }
                    val moveLbl = Label(move.nameEs, theme.labelStyle(FontRole.UI_BODY, c.textPrimary)).apply {
                        setEllipsis(true)
                    }
                    add(moveLbl).growX().minWidth(0f).prefWidth(0f).left().padRight(sp.sm)

                    val ppRow = Table().apply {
                        right()
                        add(Label("${move.currentPp}", theme.labelStyle(FontRole.STATS_MONO, c.textPrimary)))
                        add(Label(" / ${move.maxPp}", theme.labelStyle(FontRole.STATS_MONO, c.textMuted)))
                    }
                    add(ppRow).right()
                }
                movesTable.add(moveRow).growX().minWidth(0f).padBottom(sp.xs).row()
            }
            add(movesTable).growX().minWidth(0f).padBottom(sp.sm).row()
        }

        addDivider()

        // 4. Nature row (leaf icon + Naturaleza + name + +Stat/-Stat)
        val natureRow = Table().apply {
            left()
            add(Image(theme.icons.drawable(UiIcon.LEAF, c.textMuted)).apply { setScaling(Scaling.fit) })
                .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
            add(Label("Naturaleza", theme.labelStyle(FontRole.CAPTION, c.textSecondary))).padRight(sp.sm)
            add(Label(mon.natureEs, theme.labelStyle(FontRole.UI_BODY, c.textPrimary))).left().expandX()
            if (mon.naturePlusStat != null) {
                add(Label(mon.naturePlusStat, theme.labelStyle(FontRole.CAPTION, c.partyStatPlusGreen))).padRight(sp.xs)
            }
            if (mon.natureMinusStat != null) {
                add(Label(mon.natureMinusStat, theme.labelStyle(FontRole.CAPTION, c.partyStatMinusRed)))
            }
        }
        add(natureRow).growX().padBottom(sp.md).row()

        addDivider()

        // 5. Held Item row (8953 / 8959)
        val itemBox = Table().apply {
            background = theme.partySpriteBoxDrawable()
            center()
            val itemDrawable = mon.heldItemKey?.let { theme.icons.itemDrawable(it) }
            if (itemDrawable != null) {
                add(Image(itemDrawable).apply { setScaling(Scaling.none) })
                    .size(sz.itemIconSize, sz.itemIconSize)
            } else {
                add(Image(theme.icons.drawable(UiIcon.BAG, c.textDisabled)).apply { setScaling(Scaling.fit) })
                    .size(sz.iconSm, sz.iconSm)
            }
        }
        val itemTextCol = Table().apply {
            left()
            val itemTitle = mon.heldItemNameEs ?: "Ninguno"
            val itemColor = if (mon.hasHeldItem) c.textPrimary else c.textDisabled
            val itemLbl = Label(itemTitle, theme.labelStyle(FontRole.UI_BODY, itemColor)).apply {
                setEllipsis(true)
            }
            add(itemLbl).left().growX().minWidth(0f).prefWidth(0f).row()
            add(Label("Objeto equipado", theme.labelStyle(FontRole.CAPTION, c.textMuted))).left()
        }
        val heldRow = Table().apply {
            left()
            add(itemBox).size(sz.partyPopoverItemBoxSize, sz.partyPopoverItemBoxSize).padRight(sp.md)
            add(itemTextCol).growX().minWidth(0f).left()
        }
        add(heldRow).growX().minWidth(0f).padBottom(sp.md).row()

        // 6. Footer action hints (8953 / 8959)
        val footerRow = Table().apply {
            left()
            add(hintPill("Clic")).padRight(sp.xs)
            add(ThemedLabel("acciones", FontRole.CAPTION, theme) { it.textMuted }).padRight(sp.md)
            add(hintPill("Clic der.")).padRight(sp.xs)
            add(ThemedLabel("resumen (posp.)", FontRole.CAPTION, theme) { it.textMuted })
        }
        add(footerRow).left()
    }

    private fun hintPill(text: String): Table {
        val sp = theme.tokens.spacing
        val c = theme.tokens.colors
        return Table().apply {
            background = theme.partyHintPillDrawable()
            pad(sp.xxs, sp.sm, sp.xxs, sp.sm)
            add(Label(text, theme.labelStyle(FontRole.CAPTION, c.textSecondary)))
        }
    }

    private fun addDivider() {
        val sp = theme.tokens.spacing
        val c = theme.tokens.colors
        add(Image(theme.solidDrawable(c.popupDivider)))
            .growX().height(theme.tokens.borders.thinPx.toFloat())
            .padBottom(sp.sm).row()
    }

    override fun applyTheme(theme: ThemeEngine) {
        boundMember?.let { rebuildContent(it) }
        invalidateHierarchy()
    }
}
