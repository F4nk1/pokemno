package com.pokemno.client.gdx.screens

import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.input.InputAction
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode

data class EscMenuState(
    val locationName: String,
    val zoneTypeTag: String,
    val channelNumber: Int,
    val clockText: String,
    val weatherText: String,
    val moneyAmount: Int,
    val followerName: String?,
)

interface EscMenuActions {
    fun onOpenParty()
    fun onOpenBag()
    fun onOpenTrainer()
    fun onOpenPokedex()
    fun onOpenCustomization()
    fun onOpenFriends()
    fun onOpenTeam()
    fun onCycleChannel(): Int
    fun onNearbyPlayers()
    fun onCycleFollower(): String?
    fun onOpenGtl()
    fun onOpenMail()
    fun onOpenGiftShop()
    fun onPvpAction(label: String)
    fun onSessionInfo(label: String)
    fun onOpenSettings()
    fun onRequestLogout()
    fun onRequestExit()
}

/**
 * Fase 3 — Pantalla 2: Menú principal en juego (Menú Esc).
 * Replica fielmente las capturas 9025 y 9030 usando exclusivamente DesignTokens y UiButton:
 * - Overlay centrado #1F2433 sobre scrim atenuado, manteniendo HUD y chat visibles detrás.
 * - Cabecera: Ruta/Canal + Reloj/Clima a la izquierda; Dinero + Ajustes + Volver [Esc] a la derecha.
 * - 4 columnas: TÚ (5), COMUNIDAD (8), JCJ (4) y SESIÓN (3 arriba + Cerrar sesión / Salir abajo).
 * - Navegación completa por teclado/mando (FocusPolicy.SpatialFallback) y ratón/táctil.
 */
class EscMenuOverlay(
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean,
    private val actions: EscMenuActions,
) : Table(), ThemeAware {

    val overlayId: String = "esc-menu-overlay"

    private val cardPanel = Table()
    private val headerLocationLbl = ThemedLabel("", FontRole.TITLE, theme) { it.textPrimary }.apply {
        setEllipsis(true)
    }
    private val headerZoneChLbl = ThemedLabel("", FontRole.CAPTION, theme) { it.textSecondary }
    private val headerClockLbl = ThemedLabel("", FontRole.CAPTION, theme) { it.textPrimary }
    private val headerWeatherLbl = ThemedLabel("", FontRole.CAPTION, theme) { it.textSecondary }
    private val headerMoneyLbl = ThemedLabel("", FontRole.TITLE, theme) { it.textPrimary }.apply {
        setAlignment(Align.right)
    }

    private val allFocusables = mutableListOf<UiButton>()
    private lateinit var channelBtn: UiButton
    private lateinit var followerBtn: UiButton
    private lateinit var returnBtn: UiButton
    private lateinit var settingsBtn: UiButton

    private var currentState = EscMenuState(
        locationName = "Ruta 102",
        zoneTypeTag = "Ruta",
        channelNumber = 1,
        clockText = "Vie 12:10 • Invierno •",
        weatherText = "Despejado",
        moneyAmount = 88430,
        followerName = "Blastoise",
    )

    private val focusScope = FocusScope(
        scopeId = overlayId,
        policy = FocusPolicy.SpatialFallback,
    )

    init {
        setFillParent(true)
        center()
        isVisible = false

        // Clicking on dimmed backdrop outside the card closes the Esc Menu
        addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                if (event.target == this@EscMenuOverlay) {
                    close()
                    return true
                }
                return false
            }
        })

        rebuildLayout()
        applyTheme(theme)
    }

    fun open(state: EscMenuState, onClosed: () -> Unit = {}) {
        currentState = state
        rebuildLayout()
        applyTheme(theme)
        updateResponsiveWidth()

        isVisible = true
        toFront()
        router.overlayStack.push(
            OverlayNode(
                id = overlayId,
                layer = OverlayLayer.MODAL,
                focusScope = focusScope,
                capturesInput = true,
                closeOnCancel = true,
                onAction = { action ->
                    if (action == InputAction.MENU) {
                        close()
                        actions.onOpenSettings()
                        true
                    } else {
                        false
                    }
                },
                onClosed = {
                    isVisible = false
                    remove()
                    onClosed()
                },
            ),
        )
    }

    fun close() {
        if (router.overlayStack.contains(overlayId)) {
            router.overlayStack.pop(overlayId)
        } else {
            isVisible = false
            remove()
        }
    }

    fun updateResponsiveWidth() {
        val stageW = stage?.width ?: return
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val targetW = (stageW - sp.xl * 2f).coerceAtMost(sz.escMenuMaxWidth).coerceAtLeast(620f)
        val cell = getCell(cardPanel)
        if (cell != null) {
            cell.width(targetW)
            invalidateHierarchy()
        }
    }

    private fun rebuildLayout() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        clearChildren()
        cardPanel.clearChildren()
        allFocusables.clear()

        cardPanel.background = theme.escMenuPanelDrawable()
        cardPanel.pad(sp.xl)

        // --- HEADER ROW (9025) ---
        headerLocationLbl.setText(currentState.locationName)
        headerZoneChLbl.setText("${currentState.zoneTypeTag} • CN ${currentState.channelNumber}")
        headerClockLbl.setText(currentState.clockText)
        headerWeatherLbl.setText(currentState.weatherText)
        headerMoneyLbl.setText("$${String.format("%,d", currentState.moneyAmount)}")

        val headerLeft = Table().apply {
            left()
            val row1 = Table().apply {
                left()
                add(headerLocationLbl).left().minWidth(0f).maxWidth(sz.hudLocationMaxWidth).padRight(sp.sm)
                add(headerZoneChLbl).left().bottom()
            }
            val row2 = Table().apply {
                left()
                add(Image(theme.icons.drawable(UiIcon.SUN, c.hudSunGold)).apply { setScaling(Scaling.fit) })
                    .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
                add(headerClockLbl).left().padRight(sp.xs)
                add(Image(theme.icons.drawable(UiIcon.SUN, c.hudSunGold)).apply { setScaling(Scaling.fit) })
                    .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
                add(headerWeatherLbl).left()
            }
            add(row1).left().padBottom(sp.xxs).row()
            add(row2).left()
        }

        val moneyBlock = Table().apply {
            right()
            add(ThemedLabel("DINERO", FontRole.CAPTION, theme) { it.textMuted }).right().row()
            val moneyValRow = Table().apply {
                right()
                add(Image(theme.icons.drawable(UiIcon.COIN, c.hudCoinGold)).apply { setScaling(Scaling.fit) })
                    .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
                add(headerMoneyLbl).right()
            }
            add(moneyValRow).right()
        }

        settingsBtn = UiButton(
            focusId = "$overlayId:settings",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ESC_HEADER_BTN,
            leadingIcon = UiIcon.GEAR,
            fixedIconSize = sz.iconSm,
        ) {
            close()
            actions.onOpenSettings()
        }

        returnBtn = UiButton(
            focusId = "$overlayId:return",
            text = "Volver",
            trailingBadge = "[Esc]",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ESC_HEADER_BTN,
            fontRole = FontRole.UI_BODY,
        ) {
            close()
        }

        val headerRight = Table().apply {
            right()
            add(moneyBlock).right().padRight(sp.lg)
            add(settingsBtn).size(sz.escMenuHeaderBtnHeight, sz.escMenuHeaderBtnHeight).padRight(sp.sm)
            add(returnBtn).height(sz.escMenuHeaderBtnHeight)
        }

        val headerRow = Table().apply {
            add(headerLeft).left().growX().minWidth(0f).padRight(sp.md)
            add(headerRight).right()
        }

        cardPanel.add(headerRow).growX().padBottom(sp.md).row()
        cardPanel.add(Image(theme.solidDrawable(c.popupDivider)))
            .growX().height(theme.tokens.borders.thinPx.toFloat()).padBottom(sp.lg).row()

        // --- 4 COLUMNS (TÚ | COMUNIDAD | JCJ | SESIÓN) ---
        fun addColumnHeader(col: Table, title: String) {
            col.add(ThemedLabel(title, FontRole.CAPTION, theme) { it.textMuted })
                .left().padLeft(sp.xxs).padBottom(sp.sm).row()
        }

        fun addTile(
            col: Table,
            id: String,
            label: String,
            icon: UiIcon,
            badge: String? = null,
            danger: Boolean = false,
            onClick: () -> Unit,
        ): UiButton {
            val btn = UiButton(
                focusId = "$overlayId:$id",
                text = label,
                trailingBadge = badge,
                leadingIcon = icon,
                theme = theme,
                router = router,
                variant = if (danger) UiButtonVariant.ESC_MENU_DANGER else UiButtonVariant.ESC_MENU_TILE,
                fontRole = FontRole.UI_BODY,
                isMobile = isMobile,
                onActivateCallback = onClick,
            )
            allFocusables += btn
            col.add(btn).growX().minWidth(0f).height(sz.escMenuTileHeight).padBottom(sp.sm).row()
            return btn
        }

        // Column 1: TÚ
        val colYou = Table().apply { top().left() }
        addColumnHeader(colYou, "TÚ")
        addTile(colYou, "party", "Equipo", UiIcon.LIST) { close(); actions.onOpenParty() }
        addTile(colYou, "bag", "Mochila", UiIcon.BAG, "B") { close(); actions.onOpenBag() }
        addTile(colYou, "trainer", "Entrenador", UiIcon.TRAINER_CARD, "C") { close(); actions.onOpenTrainer() }
        addTile(colYou, "pokedex", "Pokédex", UiIcon.POKEDEX, "N") { close(); actions.onOpenPokedex() }
        addTile(colYou, "custom", "Personalización", UiIcon.CUSTOMIZE) { close(); actions.onOpenCustomization() }

        // Column 2: COMUNIDAD
        val colCommunity = Table().apply { top().left() }
        addColumnHeader(colCommunity, "COMUNIDAD")
        addTile(colCommunity, "friends", "Amigos", UiIcon.COMMUNITY, "V") { close(); actions.onOpenFriends() }
        addTile(colCommunity, "team", "Equipo / Clan", UiIcon.POKEBALL, "G") { close(); actions.onOpenTeam() }
        channelBtn = addTile(colCommunity, "channel", "Cambiar canal", UiIcon.GLOBE, "CN ${currentState.channelNumber}") {
            val nextCh = actions.onCycleChannel()
            currentState = currentState.copy(channelNumber = nextCh)
            rebuildLayout()
            applyTheme(theme)
            updateResponsiveWidth()
        }
        addTile(colCommunity, "nearby", "Jugadores cercanos", UiIcon.SEARCH) { close(); actions.onNearbyPlayers() }
        val followerLabel = currentState.followerName?.let { "$it >" } ?: "Ninguno"
        followerBtn = addTile(colCommunity, "follower", "Elegir seguidor", UiIcon.PAW, followerLabel) {
            val nextMon = actions.onCycleFollower()
            currentState = currentState.copy(followerName = nextMon)
            rebuildLayout()
            applyTheme(theme)
            updateResponsiveWidth()
        }
        addTile(colCommunity, "gtl", "Mercado Global", UiIcon.GLOBE, "P") { close(); actions.onOpenGtl() }
        addTile(colCommunity, "mail", "Correo", UiIcon.MAIL) { close(); actions.onOpenMail() }
        addTile(colCommunity, "shop", "Tienda de Regalos", UiIcon.GIFT) { close(); actions.onOpenGiftShop() }

        // Column 3: JCJ
        val colPvp = Table().apply { top().left() }
        addColumnHeader(colPvp, "JCJ")
        addTile(colPvp, "matchmaking", "Emparejamiento", UiIcon.PVP) { close(); actions.onPvpAction("Emparejamiento JcJ") }
        addTile(colPvp, "tourney-signup", "Inscripción torneos", UiIcon.LIST) { close(); actions.onPvpAction("Inscripción a torneos") }
        addTile(colPvp, "tourneys", "Torneos", UiIcon.INFO) { close(); actions.onPvpAction("Torneos") }
        addTile(colPvp, "pvp-stats", "Estadísticas JcJ", UiIcon.TRAINER_CARD) { close(); actions.onPvpAction("Estadísticas JcJ") }

        // Column 4: SESIÓN (3 top + Logout/Exit pinned at bottom like 9025)
        val colSession = Table().apply { top().left() }
        addColumnHeader(colSession, "SESIÓN")
        addTile(colSession, "help", "Ayuda", UiIcon.HELP) { close(); actions.onSessionInfo("Ayuda: [Esc] Menú, [M] Ajustes, [1-4] Barra") }
        addTile(colSession, "instance", "Info. de instancia", UiIcon.INFO) {
            close()
            actions.onSessionInfo("Hoenn • Canal ${currentState.channelNumber} • 12 ms")
        }
        addTile(colSession, "support", "Soporte", UiIcon.MAIL) { close(); actions.onSessionInfo("Solicitud de soporte (pospuesto)") }
        colSession.add().expandY().row()
        addTile(colSession, "logout", "Cerrar sesión", UiIcon.LOGOUT) {
            close()
            actions.onRequestLogout()
        }
        addTile(colSession, "exit", "Salir", UiIcon.POWER, danger = true) {
            close()
            actions.onRequestExit()
        }

        // Add header buttons into focus scope too
        allFocusables += settingsBtn
        allFocusables += returnBtn

        val columnsTable = Table().apply {
            top().left()
            add(colYou).grow().uniformX().minWidth(0f).padRight(sz.escMenuColGap)
            add(colCommunity).grow().uniformX().minWidth(0f).padRight(sz.escMenuColGap)
            add(colPvp).grow().uniformX().minWidth(0f).padRight(sz.escMenuColGap)
            add(colSession).grow().uniformX().minWidth(0f)
        }

        cardPanel.add(columnsTable).grow()
        add(cardPanel).width(sz.escMenuMaxWidth)

        focusScope.setItems(allFocusables)
        focusScope.defaultFocusId = allFocusables.firstOrNull()?.focusId
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.solidDrawable(theme.tokens.colors.modalScrim)
        cardPanel.background = theme.escMenuPanelDrawable()
        ThemePropagation.propagate(cardPanel, theme)
        invalidateHierarchy()
    }
}
