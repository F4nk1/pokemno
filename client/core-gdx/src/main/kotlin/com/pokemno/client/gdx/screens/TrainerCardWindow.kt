package com.pokemno.client.gdx.screens

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Stack
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.FocusBoundsHelper
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.uikit.UiTooltip
import com.pokemno.client.gdx.uikit.UiTooltipVariant
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode

data class HoennBadgeInfo(
    val index: Int,
    val nameEs: String,
    val leaderEs: String,
    val cityEs: String,
    val earned: Boolean,
)

data class TrainerCardModel(
    val trainerName: String = "Bruno",
    val issuedDateEs: String = "19/11/25",
    val trainerSpriteKey: String = "brendan",
    val pokedexCount: Int = 64,
    val moneyAmount: Int = 88_430,
    val battlePoints: Int = 0,
    val hoursPlayed: Int = 22,
    val maxObedienceLevel: Int = 50,
    val badges: List<HoennBadgeInfo> = defaultHoennBadges(earnedCount = 6),
) {
    companion object {
        fun defaultHoennBadges(earnedCount: Int = 6): List<HoennBadgeInfo> = listOf(
            HoennBadgeInfo(0, "Medalla Piedra", "Líder Petra", "Ciudad Férrica", earnedCount > 0),
            HoennBadgeInfo(1, "Medalla Puño", "Líder Marcial", "Pueblo Azuliza", earnedCount > 1),
            HoennBadgeInfo(2, "Medalla Dínamo", "Líder Erico", "Ciudad Malvalona", earnedCount > 2),
            HoennBadgeInfo(3, "Medalla Calor", "Líder Candela", "Pueblo Lavacalda", earnedCount > 3),
            HoennBadgeInfo(4, "Medalla Equilibrio", "Líder Norman", "Ciudad Petalia", earnedCount > 4),
            HoennBadgeInfo(5, "Medalla Pluma", "Líder Alana", "Ciudad Arborada", earnedCount > 5),
            HoennBadgeInfo(6, "Medalla Mente", "Líderes Vito y Leti", "Ciudad Algaria", earnedCount > 6),
            HoennBadgeInfo(7, "Medalla Lluvia", "Líder Galano", "Arrecípolis", earnedCount > 7),
        )
    }
}

/**
 * Fase 3 — Pantalla 10: Ficha de Entrenador.
 * Replica fielmente la captura de referencia 8838 usando DesignTokens, ThemeEngine,
 * IconAtlas (sprite frontal de Bruno + 8 medallas de Hoenn extraídas de PBH) y OverlayStack:
 * - Cabecera plateada arrastrable con placa de nombre, sello POKEMNO y botón × compacto.
 * - Pestaña diagonal superior derecha "Emitida dd/mm/aa".
 * - Cuerpo oscuro con retrato cuadriculado de PBH (2× nítido) y 5 filas de estadísticas con iconos pixel art.
 * - Estuche inferior de 8 medallas de Hoenn interactivas con tooltip blanco de inspección.
 */
class TrainerCardWindow(
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val onNotice: (String) -> Unit = {},
) : Table(), ThemeAware {

    val overlayId: String = "trainer-card-overlay"

    private var model: TrainerCardModel = TrainerCardModel()
    private var selectedBadgeIdx: Int? = null
    private var suppressFocusTooltip: Boolean = false
    private var onClosedCallback: (() -> Unit)? = null

    // Dragging support on silver header bar (matches DraggableWindow ergonomics)
    private var dragging: Boolean = false
    private val dragStartStage = Vector2()
    private val dragStartWin = Vector2()

    private val headerStrip = Table()
    private val namePlate = Table()
    private val nameLabel = Label("", theme.labelStyle(FontRole.TITLE, theme.tokens.colors.trainerCardNameText)).apply {
        setAlignment(Align.left)
        setEllipsis(true)
    }
    private val wordmarkShadow = Label("POKEMNO", theme.labelStyle(FontRole.TITLE, theme.tokens.colors.trainerCardWordmarkOutline))
    private val wordmarkFill = Label("POKEMNO", theme.labelStyle(FontRole.TITLE, theme.tokens.colors.trainerCardWordmarkFill))
    private val closeBtn = Table()
    private val closeIconImg = Image().apply { setScaling(Scaling.fit) }
    private var closeHovered: Boolean = false

    private val issuedBar = Table()
    private val issuedTab = Table()
    private val issuedLabel = Label("", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
        setAlignment(Align.center)
    }

    private val contentRow = Table()
    private val portraitBox = Table()
    private val portraitImg = Image().apply { setScaling(Scaling.fit) }
    private val statsColumn = Table()

    private val badgeTray = Table()
    private val badgeSlots = mutableListOf<BadgeSlotWidget>()
    private val badgeTooltip = UiTooltip(theme, UiTooltipVariant.INSPECTION_LIGHT, showPointer = true, pointerOnTop = false).apply {
        isVisible = false
    }

    private val badgeFocusScope = FocusScope(
        scopeId = "trainer-card:badges",
        policy = FocusPolicy.SpatialFallback,
    )

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        pad(3f)

        closeBtn.center().add(closeIconImg).size(sz.iconXs, sz.iconXs)
        closeBtn.addListener(object : InputListener() {
            override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    closeHovered = true
                    refreshCloseVisuals()
                }
            }

            override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1) {
                    closeHovered = false
                    refreshCloseVisuals()
                }
            }

            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean = true

            override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                if (x in 0f..closeBtn.width && y in 0f..closeBtn.height) {
                    close()
                }
            }
        })

        // 1. Silver metallic header strip (draggable)
        namePlate.left().pad(sp.xxs, sp.md, sp.xxs, sp.md)
        namePlate.add(nameLabel).growX().minWidth(0f).left()

        val wordmarkStack = Stack().apply {
            add(Table().apply { padTop(1f).padLeft(1f); add(wordmarkShadow) })
            add(Table().apply { add(wordmarkFill) })
        }

        headerStrip.left().pad(sp.xs, sp.md, sp.xs, sp.sm)
        headerStrip.add(namePlate).growX().minWidth(0f).height(26f).padRight(sp.md)
        headerStrip.add(wordmarkStack).right().padRight(sp.sm)
        headerStrip.add(closeBtn).size(sz.iconLg, sz.iconLg).right()
        installHeaderDragListener()

        // 2. Right-aligned chamfered Issued date ribbon
        issuedTab.center().pad(sp.xxs, sp.lg, sp.xxs, sp.md)
        issuedTab.add(issuedLabel).center()
        issuedBar.right()
        issuedBar.add(issuedTab).width(sz.trainerCardIssuedWidth).height(sz.trainerCardIssuedHeight).right()

        // 3. Body: Gridded PBH Portrait + 5 Stat Rows
        portraitBox.center().pad(sp.xxs)
        portraitBox.add(portraitImg).size(sz.trainerCardSpriteSize, sz.trainerCardSpriteSize).center()

        contentRow.left().pad(sp.none, sp.xl, sp.sm, sp.xl)
        contentRow.add(portraitBox).size(sz.trainerCardPortraitWidth, sz.trainerCardPortraitHeight).top().padRight(sp.xl)
        contentRow.add(statsColumn).growX().minWidth(0f).top().padTop(sp.xs)

        // 4. Bottom Badge Case Tray (8 Hoenn badges)
        badgeTray.center().pad(sp.sm, sp.lg, sp.sm, sp.lg)

        add(headerStrip).growX().height(sz.trainerCardHeaderHeight).row()
        add(issuedBar).growX().row()
        add(contentRow).grow().minWidth(0f).row()
        add(badgeTray).growX().height(sz.trainerCardBadgeTrayHeight)

        isVisible = false
        rebuildFromModel()
        applyTheme(theme)
    }

    private fun installHeaderDragListener() {
        headerStrip.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                if (event.target != null && event.target.isDescendantOf(closeBtn)) return false
                dragging = true
                badgeTooltip.hideTooltip()
                toFront()
                dragStartStage.set(event.stageX, event.stageY)
                dragStartWin.set(this@TrainerCardWindow.x, this@TrainerCardWindow.y)
                return true
            }

            override fun touchDragged(event: InputEvent, x: Float, y: Float, pointer: Int) {
                if (!dragging) return
                val dx = event.stageX - dragStartStage.x
                val dy = event.stageY - dragStartStage.y
                setPositionClamped(dragStartWin.x + dx, dragStartWin.y + dy)
            }

            override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                dragging = false
            }
        })
    }

    fun open(cardModel: TrainerCardModel = this.model, onClosed: () -> Unit = {}) {
        model = cardModel
        onClosedCallback = onClosed
        selectedBadgeIdx = null
        badgeTooltip.hideTooltip()
        rebuildFromModel()
        updateResponsiveSize(centerOnStage = true)
        isVisible = true
        toFront()
        attachTooltipToStage()

        if (!router.overlayStack.contains(overlayId)) {
            suppressFocusTooltip = true
            router.overlayStack.push(
                OverlayNode(
                    id = overlayId,
                    layer = OverlayLayer.SCREEN,
                    focusScope = badgeFocusScope,
                    capturesInput = true,
                    closeOnCancel = true,
                    onClosed = {
                        badgeTooltip.hideTooltip()
                        isVisible = false
                        remove()
                        badgeTooltip.remove()
                        onClosedCallback?.invoke()
                    },
                ),
            )
            suppressFocusTooltip = false
        }
    }

    fun close() {
        badgeTooltip.hideTooltip()
        if (router.overlayStack.contains(overlayId)) {
            router.overlayStack.pop(overlayId)
        } else {
            isVisible = false
            remove()
            badgeTooltip.remove()
        }
    }

    fun updateResponsiveSize(centerOnStage: Boolean = false) {
        val st = stage ?: return
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val maxW = (st.width - sp.xl * 2f).coerceAtLeast(sz.trainerCardMinWidth.coerceAtMost(st.width - sp.md))
        val targetW = sz.trainerCardWidth.coerceAtMost(maxW)
        val targetH = sz.trainerCardHeight.coerceAtMost(st.height - sp.xl * 2f)
        setSize(targetW, targetH)

        if (centerOnStage) {
            setPositionClamped((st.width - width) * 0.5f, (st.height - height) * 0.5f)
        } else {
            clampToStage()
        }
    }

    fun setupForQa(
        customModel: TrainerCardModel? = null,
        hoverBadgeIndex: Int? = null,
    ) {
        suppressFocusTooltip = true
        badgeTooltip.hideTooltip()
        selectedBadgeIdx = null
        if (customModel != null) {
            model = customModel
            rebuildFromModel()
        }
        updateResponsiveSize(centerOnStage = true)
        validate()
        suppressFocusTooltip = false

        badgeSlots.forEach { it.clearFocusVisual() }
        if (hoverBadgeIndex != null) {
            val slot = badgeSlots.getOrNull(hoverBadgeIndex)
            if (slot != null) {
                selectedBadgeIdx = hoverBadgeIndex
                slot.refreshVisuals()
                showBadgeTooltip(slot, slot.badge)
            }
        }
    }

    private fun attachTooltipToStage() {
        val st = stage ?: return
        if (badgeTooltip.stage == null) st.addActor(badgeTooltip)
        badgeTooltip.toFront()
    }

    private fun rebuildFromModel() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        nameLabel.setText(model.trainerName)
        issuedLabel.setText("Emitida ${model.issuedDateEs}")
        portraitImg.drawable = theme.icons.trainerFrontDrawable(model.trainerSpriteKey)

        // 5 Stats rows matching 8838
        statsColumn.clearChildren()
        statsColumn.left().top()
        val formattedMoney = "$${String.format("%,d", model.moneyAmount)}"
        val hoursLabel = if (model.hoursPlayed == 1) "1 hora" else "${model.hoursPlayed} horas"
        val statRows = listOf(
            "pokedex" to "Pokédex: ${model.pokedexCount}",
            "money" to "Dinero: $formattedMoney",
            "bp" to "Puntos de Batalla: ${model.battlePoints}",
            "clock" to "Tiempo de juego: $hoursLabel",
            "obedience" to "Obediencia máx.: Nv. ${model.maxObedienceLevel}",
        )
        statRows.forEachIndexed { idx, (iconKey, text) ->
            val row = Table().apply {
                left()
                val iconDrawable = theme.icons.trainerStatIconDrawable(iconKey)
                if (iconDrawable != null) {
                    add(Image(iconDrawable).apply { setScaling(Scaling.fit) })
                        .size(sz.trainerCardStatIconSize, sz.trainerCardStatIconSize)
                        .padRight(sp.sm)
                }
                add(Label(text, theme.labelStyle(FontRole.UI_BODY, c.textPrimary)).apply {
                    setEllipsis(true)
                }).growX().minWidth(0f).left()
            }
            val padB = if (idx == statRows.lastIndex) sp.none else sp.md
            statsColumn.add(row).growX().minWidth(0f).left().padBottom(padB).row()
        }

        // 8 Hoenn badge slots
        badgeTray.clearChildren()
        badgeSlots.clear()
        val slotSize = sz.trainerCardBadgeSlotSize
        model.badges.forEachIndexed { idx, badge ->
            val slot = BadgeSlotWidget(badge)
            badgeSlots += slot
            val padR = if (idx == model.badges.lastIndex) sp.none else sp.sm
            badgeTray.add(slot).size(slotSize, slotSize).padRight(padR)
        }
        badgeFocusScope.setItems(badgeSlots)
        badgeFocusScope.defaultFocusId = badgeSlots.firstOrNull()?.focusId
    }

    private fun showBadgeTooltip(anchor: Actor, badge: HoennBadgeInfo) {
        val st = stage ?: return
        attachTooltipToStage()
        val meta = if (badge.earned) {
            listOf(badge.leaderEs, badge.cityEs)
        } else {
            listOf("Sin obtener", badge.cityEs)
        }
        val desc = if (badge.earned) "Medalla oficial de la Liga Hoenn." else "Derrota a ${badge.leaderEs} para obtenerla."
        badgeTooltip.showInspection(title = badge.nameEs, metadata = meta, description = desc)
        val topCenter = anchor.localToStageCoordinates(Vector2(anchor.width * 0.5f, anchor.height))
        badgeTooltip.positionAbove(topCenter.x, topCenter.y, st.width, st.height)
        badgeTooltip.toFront()
    }

    private fun setPositionClamped(targetX: Float, targetY: Float) {
        val st = stage ?: return
        val maxX = (st.width - width).coerceAtLeast(0f)
        val maxY = (st.height - height).coerceAtLeast(0f)
        setPosition(targetX.coerceIn(0f, maxX), targetY.coerceIn(0f, maxY))
    }

    private fun clampToStage() = setPositionClamped(x, y)

    private fun refreshCloseVisuals() {
        val c = theme.tokens.colors
        closeIconImg.drawable = theme.icons.drawable(UiIcon.CLOSE_X, c.trainerCardNameText)
        closeBtn.background = if (closeHovered) theme.solidDrawable(c.trainerCardNamePlateBg) else null
    }

    override fun applyTheme(theme: ThemeEngine) {
        val c = theme.tokens.colors
        background = theme.trainerCardFrameDrawable()
        headerStrip.background = theme.trainerCardHeaderDrawable()
        namePlate.background = theme.trainerCardNamePlateDrawable()
        nameLabel.style = theme.labelStyle(FontRole.TITLE, c.trainerCardNameText)
        wordmarkShadow.style = theme.labelStyle(FontRole.TITLE, c.trainerCardWordmarkOutline)
        wordmarkFill.style = theme.labelStyle(FontRole.TITLE, c.trainerCardWordmarkFill)
        refreshCloseVisuals()
        issuedTab.background = theme.trainerCardIssuedTabDrawable()
        issuedLabel.style = theme.labelStyle(FontRole.CAPTION, c.textPrimary)
        portraitBox.background = theme.trainerCardPortraitBoxDrawable()
        badgeTray.background = theme.trainerCardBadgeTrayDrawable()
        badgeTooltip.applyTheme(theme)
        badgeSlots.forEach { it.refreshVisuals() }
        ThemePropagation.propagate(statsColumn, theme)
    }

    private inner class BadgeSlotWidget(
        val badge: HoennBadgeInfo,
    ) : Table(), Focusable {

        override val focusId: String = "trainer-card:badge:${badge.index}"
        override var isFocusableEnabled: Boolean = true
        override var isFocusableVisible: Boolean = true

        private var hovered = false
        private var pressed = false
        private var focused = false
        private val stageTmp = Vector2()

        override val focusBounds: FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                pressed -> UiControlState.PRESSED
                focused || selectedBadgeIdx == badge.index -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sz = theme.tokens.sizes
            center()
            if (badge.earned) {
                val drawable = theme.icons.trainerBadgeDrawable(badge.index)
                if (drawable != null) {
                    add(Image(drawable).apply { setScaling(Scaling.fit) })
                        .size(sz.trainerCardBadgeIconSize, sz.trainerCardBadgeIconSize)
                        .center()
                }
            }
            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        router.onPointerHover(focusId)
                        refreshVisuals()
                        showBadgeTooltip(this@BadgeSlotWidget, badge)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        refreshVisuals()
                        badgeTooltip.hideTooltip()
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    pressed = true
                    refreshVisuals()
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    refreshVisuals()
                    if (wasPressed && x in 0f..width && y in 0f..height) {
                        activateBadge()
                    }
                }
            })
            refreshVisuals()
        }

        private fun activateBadge() {
            selectedBadgeIdx = badge.index
            badgeSlots.forEach { it.refreshVisuals() }
            val status = if (badge.earned) "${badge.leaderEs} (${badge.cityEs})" else "Sin obtener"
            onNotice("${badge.nameEs} — $status")
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            refreshVisuals()
            if (focused) {
                if (!suppressFocusTooltip && isVisible && stage != null && width > 0f && height > 0f) {
                    showBadgeTooltip(this, badge)
                }
            } else if (!hovered) {
                badgeTooltip.hideTooltip()
            }
        }

        override fun onActivate() = activateBadge()

        fun clearFocusVisual() {
            focused = false
            hovered = false
            pressed = false
            refreshVisuals()
        }

        fun refreshVisuals() {
            background = theme.trainerCardBadgeSlotDrawable(state)
        }
    }
}
