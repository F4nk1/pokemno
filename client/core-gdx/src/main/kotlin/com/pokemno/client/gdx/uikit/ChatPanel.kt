package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.theme.UiTabStyle
import com.pokemno.client.input.TextInputTarget
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.platform.PlatformBridge

enum class ChatChannel(val displayName: String, val tag: String) {
    LOCAL("Local", "[Local]"),
    GLOBAL("Global", "[Global][ES]"),
    TRADE("Comercio", "[Comercio]"),
    WHISPERS("Susurros", "[Susurro]"),
    BATTLE("Batalla", "[Batalla]"),
    SYSTEM("Sistema", "[Sistema]"),
}

data class ChatMessage(
    val channel: ChatChannel,
    val sender: String,
    val body: String,
    val highlightedLink: String? = null,
)

/**
 * Component 8: Collapsible MMO Chat panel replicating references 8581 / 8588 (collapsed) & 8594 (expanded).
 * - Channel tabs (Local, Global, Trade, Whispers, Battle) + working utility icons (Sound, Lock, Clear, Minimize).
 * - Scrollable wrapped message log with empty-channel state and thin white scrollbar.
 * - Bottom bar: send-channel switcher, SafeTextField wired to InputRouter.textCapture, Link, and Send.
 * - Every button has real working behavior (zero dead buttons).
 */
class ChatPanel(
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val platformBridge: PlatformBridge,
    initialExpanded: Boolean = true,
    private val onStatusNotice: (String) -> Unit = {},
) : Table(), ThemeAware {

    private var expanded: Boolean = initialExpanded
    private var activeTabChannel: ChatChannel = ChatChannel.LOCAL
    private var sendModeIndex: Int = 0
    private val sendModes = listOf(
        "Normal" to ChatChannel.LOCAL,
        "Global" to ChatChannel.GLOBAL,
        "Comercio" to ChatChannel.TRADE,
    )

    private var soundMuted: Boolean = false
    private var locked: Boolean = false

    private val allMessages = mutableListOf<ChatMessage>()

    private val collapsedButton: CollapsedChatButton
    private val expandedRoot = Table()
    private val topBar = Table()
    private val channelTabs: UiTabBar
    private val logTable = Table()
    private val logScroll: ScrollPane
    private val emptyLogLabel = ThemedLabel("Sin mensajes en este canal.", FontRole.CAPTION, theme) { it.textMuted }

    private val soundBtn: UiButton
    private val lockBtn: UiButton
    private val clearBtn: UiButton
    private val collapseBtn: UiButton

    private val channelSelectBtn: UiButton
    private val inputField: ChatInputBox
    private val linkBtn: UiButton
    private val sendBtn: UiButton

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        bottom().left()

        collapsedButton = CollapsedChatButton {
            setExpanded(true)
        }

        val tabItems = listOf(
            UiTabItem("local", "Local"),
            UiTabItem("global", "Global"),
            UiTabItem("trade", "Comercio"),
            UiTabItem("whispers", "Susurros"),
            UiTabItem("battle", "Batalla"),
        )
        channelTabs = UiTabBar(UiTabStyle.CHAT_COMPACT, tabItems, theme, initialIndex = 0) { idx, _ ->
            activeTabChannel = when (idx) {
                0 -> ChatChannel.LOCAL
                1 -> ChatChannel.GLOBAL
                2 -> ChatChannel.TRADE
                3 -> ChatChannel.WHISPERS
                else -> ChatChannel.BATTLE
            }
            rebuildLog()
        }

        soundBtn = UiButton(
            focusId = "chat:sound",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.SOUND_ON,
            fixedIconSize = sz.iconSm,
        ) {
            soundMuted = !soundMuted
            soundBtn.setSelectedState(soundMuted)
            onStatusNotice(if (soundMuted) "Alertas de chat silenciadas" else "Alertas de chat activadas")
        }

        lockBtn = UiButton(
            focusId = "chat:lock",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.LOCK,
            fixedIconSize = sz.iconSm,
        ) {
            locked = !locked
            lockBtn.setSelectedState(locked)
            inputField.setEnabledState(!locked)
            linkBtn.setEnabledState(!locked)
            sendBtn.setEnabledState(!locked)
            onStatusNotice(if (locked) "Chat bloqueado (solo lectura)" else "Chat desbloqueado")
        }

        clearBtn = UiButton(
            focusId = "chat:clear",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.CLOSE_X,
            fixedIconSize = sz.iconXs,
        ) {
            allMessages.removeAll { it.channel == activeTabChannel }
            rebuildLog()
            onStatusNotice("Canal ${activeTabChannel.displayName} vaciado")
        }

        collapseBtn = UiButton(
            focusId = "chat:collapse",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.MINIMIZE,
            fixedIconSize = sz.iconSm,
        ) {
            setExpanded(false)
        }

        topBar.pad(sp.xxs, sp.xs, sp.xxs, sp.xs)
        topBar.add(channelTabs).left().expandX()
        topBar.add(soundBtn).size(sz.iconButtonSize, sz.iconButtonSize).padLeft(sp.xxs)
        topBar.add(lockBtn).size(sz.iconButtonSize, sz.iconButtonSize).padLeft(sp.xxs)
        topBar.add(clearBtn).size(sz.iconButtonSize, sz.iconButtonSize).padLeft(sp.xxs)
        topBar.add(collapseBtn).size(sz.iconButtonSize, sz.iconButtonSize).padLeft(sp.xxs)

        logTable.top().left().pad(sp.xs, sp.sm, sp.xs, sp.sm)
        logScroll = ScrollPane(logTable, theme.scrollPaneStyle()).apply {
            setFadeScrollBars(false)
            setOverscroll(false, false)
            setScrollingDisabled(true, false)
        }

        channelSelectBtn = UiButton(
            focusId = "chat:mode",
            text = sendModes[sendModeIndex].first,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            sendModeIndex = (sendModeIndex + 1) % sendModes.size
            channelSelectBtn.setText(sendModes[sendModeIndex].first)
        }

        inputField = ChatInputBox(
            fieldId = "chat:input",
            placeholder = "Escribe un mensaje...",
            onSubmitMessage = { submitCurrentInput() },
        )

        linkBtn = UiButton(
            focusId = "chat:link",
            text = "Enlace",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            inputField.appendSnippet("[Super Poción] ")
        }

        sendBtn = UiButton(
            focusId = "chat:send",
            text = "Enviar",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            submitCurrentInput()
        }

        val inputRow = Table().apply {
            pad(sp.xs)
            add(channelSelectBtn).width(sz.chatChannelBtnWidth).height(sz.chatInputHeight).padRight(sp.xs)
            add(inputField).growX().minWidth(0f).height(sz.chatInputHeight).padRight(sp.xs)
            add(linkBtn).width(sz.chatActionBtnWidth).height(sz.chatInputHeight).padRight(sp.xs)
            add(sendBtn).width(sz.chatActionBtnWidth).height(sz.chatInputHeight)
        }

        expandedRoot.top().left()
        expandedRoot.add(topBar).growX().row()
        expandedRoot.add(logScroll).grow().row()
        expandedRoot.add(inputRow).growX()

        rebuildShell()
        applyTheme(theme)
    }

    fun isExpanded(): Boolean = expanded

    fun setExpanded(open: Boolean) {
        expanded = open
        if (!open) {
            inputField.stopEditing()
        }
        rebuildShell()
    }

    fun appendMessage(message: ChatMessage) {
        allMessages += message
        rebuildLog()
        logScroll.layout()
        logScroll.scrollPercentY = 1f
    }

    fun seedSampleMessages() {
        allMessages.clear()
        allMessages += listOf(
            ChatMessage(ChatChannel.SYSTEM, "", "Bienvenido a Hoenn (CH 1). Usa [Tab] o clic para cambiar de canal."),
            ChatMessage(ChatChannel.LOCAL, "Aura", "¿Alguien para intercambiar un Ralts en Ciudad Petalia?"),
            ChatMessage(ChatChannel.LOCAL, "Bruno", "Mira lo que encontré en Ruta 102:", highlightedLink = "[Super Poción]"),
            ChatMessage(ChatChannel.GLOBAL, "Entrenador01", "Mensaje largo de prueba para comprobar el ajuste automático de líneas dentro del registro de chat sin recortar palabras ni desbordar el borde derecho."),
            ChatMessage(ChatChannel.TRADE, "Mercader", "Compro Bayas Aranja x20 o cambio por Poké Ball.", highlightedLink = "[Baya Aranja]"),
            ChatMessage(ChatChannel.BATTLE, "", "¡Blastoise usó Hidrobomba! ¡Es muy eficaz!"),
        )
        rebuildLog()
    }

    private fun submitCurrentInput() {
        val text = inputField.consumeText().trim()
        if (text.isEmpty()) return
        val targetChannel = sendModes[sendModeIndex].second
        appendMessage(ChatMessage(targetChannel, "Tú", text))
    }

    private fun rebuildShell() {
        val sz = theme.tokens.sizes
        clearChildren()
        if (expanded) {
            add(expandedRoot).width(sz.chatWidth).height(sz.chatHeight)
        } else {
            add(collapsedButton).size(sz.chatCollapsedSize, sz.chatCollapsedSize)
        }
        pack()
        invalidateHierarchy()
    }

    private fun rebuildLog() {
        val sp = theme.tokens.spacing
        val c = theme.tokens.colors
        logTable.clearChildren()

        val filtered = allMessages.filter { msg ->
            if (activeTabChannel == ChatChannel.LOCAL) {
                msg.channel == ChatChannel.LOCAL || msg.channel == ChatChannel.SYSTEM
            } else {
                msg.channel == activeTabChannel
            }
        }

        if (filtered.isEmpty()) {
            logTable.add(emptyLogLabel).growX().left().pad(sp.md)
            logTable.invalidateHierarchy()
            return
        }

        for (msg in filtered) {
            val prefixHex = toHexRgb(c.chatPrefixText)
            val bodyHex = toHexRgb(channelColor(msg.channel))
            val linkHex = toHexRgb(c.chatLinkText)
            val prefixRaw = if (msg.sender.isNotEmpty()) "${msg.channel.tag} ${msg.sender}: " else "${msg.channel.tag} "
            val markupLine = buildString {
                append("[#").append(prefixHex).append(']').append(escapeMarkup(prefixRaw))
                append("[#").append(bodyHex).append(']').append(escapeMarkup(msg.body))
                if (msg.highlightedLink != null) {
                    append(' ').append("[#").append(linkHex).append(']').append(escapeMarkup(msg.highlightedLink))
                }
                append("[]")
            }
            val lbl = Label(markupLine, theme.labelStyle(FontRole.CHAT, c.chatPrefixText)).apply {
                wrap = true
                setAlignment(Align.left)
            }
            logTable.add(lbl).growX().minWidth(0f).left().padBottom(sp.xxs).row()
        }
        logTable.invalidateHierarchy()
    }

    private fun escapeMarkup(raw: String): String = raw.replace("[", "[[")

    private fun toHexRgb(color: Color): String {
        val r = (color.r * 255f).toInt().coerceIn(0, 255)
        val g = (color.g * 255f).toInt().coerceIn(0, 255)
        val b = (color.b * 255f).toInt().coerceIn(0, 255)
        return "%02X%02X%02X".format(r, g, b)
    }

    private fun channelColor(channel: ChatChannel): Color {
        val c = theme.tokens.colors
        return when (channel) {
            ChatChannel.LOCAL -> c.chatChannelLocal
            ChatChannel.GLOBAL -> c.chatChannelGlobal
            ChatChannel.TRADE -> c.chatChannelTrade
            ChatChannel.WHISPERS -> c.chatChannelWhisper
            ChatChannel.BATTLE -> c.chatChannelBattle
            ChatChannel.SYSTEM -> c.chatChannelSystem
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        expandedRoot.background = theme.chatPanelDrawable()
        logScroll.style = theme.scrollPaneStyle()
        emptyLogLabel.applyTheme(theme)
        collapsedButton.applyVisuals(theme)
        channelTabs.applyTheme(theme)
        soundBtn.applyTheme(theme)
        lockBtn.applyTheme(theme)
        clearBtn.applyTheme(theme)
        collapseBtn.applyTheme(theme)
        channelSelectBtn.applyTheme(theme)
        inputField.applyVisuals(theme)
        linkBtn.applyTheme(theme)
        sendBtn.applyTheme(theme)
        rebuildLog()
        invalidateHierarchy()
    }

    private inner class CollapsedChatButton(
        private val onOpen: () -> Unit,
    ) : Table() {
        private var hovered = false
        private var pressed = false
        private val icon = Image(theme.icons.drawable(UiIcon.CHAT, theme.tokens.colors.iconTintDefault)).apply {
            setScaling(Scaling.fit)
        }

        init {
            val sz = theme.tokens.sizes
            center()
            add(icon).size(sz.iconMd, sz.iconMd)
            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        applyVisuals(theme)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        applyVisuals(theme)
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    pressed = true
                    applyVisuals(theme)
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    applyVisuals(theme)
                    if (wasPressed && x in 0f..width && y in 0f..height) {
                        onOpen()
                    }
                }
            })
            applyVisuals(theme)
        }

        fun applyVisuals(theme: ThemeEngine) {
            val st = when {
                pressed -> UiControlState.PRESSED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }
            background = theme.chatCollapsedDrawable(st)
            icon.drawable = theme.icons.drawable(UiIcon.CHAT, theme.tokens.colors.iconTintDefault)
        }
    }

    private inner class ChatInputBox(
        override val fieldId: String,
        private val placeholder: String,
        private val maxLength: Int = 120,
        private val onSubmitMessage: () -> Unit,
    ) : Table(), TextInputTarget {

        private val buffer = StringBuilder()
        private var editing = false
        private var hovered = false
        private var enabled = true
        private val label = Label(placeholder, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textMuted)).apply {
            setAlignment(Align.left)
            setEllipsis(true)
        }

        init {
            val sp = theme.tokens.spacing
            pad(sp.xxs, sp.sm, sp.xxs, sp.sm)
            left()
            add(label).growX().minWidth(0f).left()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1 && enabled) {
                        hovered = true
                        applyVisuals(theme)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        applyVisuals(theme)
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    if (!enabled) return false
                    beginEditing()
                    return true
                }
            })
            applyVisuals(theme)
        }

        fun setEnabledState(isEnabled: Boolean) {
            enabled = isEnabled
            if (!isEnabled) stopEditing()
            applyVisuals(theme)
        }

        fun beginEditing() {
            editing = true
            router.textCapture.beginCapture(this)
            platformBridge.setSoftKeyboardVisible(true)
            applyVisuals(theme)
        }

        fun stopEditing() {
            if (!editing) return
            editing = false
            router.textCapture.endCapture(fieldId)
            platformBridge.setSoftKeyboardVisible(false)
            applyVisuals(theme)
        }

        fun appendSnippet(snippet: String) {
            if (!enabled) return
            if (buffer.length + snippet.length <= maxLength) {
                buffer.append(snippet)
                applyVisuals(theme)
            }
        }

        fun consumeText(): String {
            val text = buffer.toString()
            buffer.setLength(0)
            stopEditing()
            applyVisuals(theme)
            return text
        }

        override fun onCharacterTyped(ch: Char) {
            if (enabled && buffer.length < maxLength && !ch.isISOControl()) {
                buffer.append(ch)
                applyVisuals(theme)
            }
        }

        override fun onBackspace() {
            if (enabled && buffer.isNotEmpty()) {
                buffer.deleteCharAt(buffer.lastIndex)
                applyVisuals(theme)
            }
        }

        override fun onSubmit() {
            onSubmitMessage()
        }

        override fun onCancelEdit() {
            editing = false
            platformBridge.setSoftKeyboardVisible(false)
            applyVisuals(theme)
        }

        fun applyVisuals(theme: ThemeEngine) {
            val st = when {
                !enabled -> UiControlState.DISABLED
                editing -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }
            background = theme.chatInputDrawable(st)
            val c = theme.tokens.colors
            val display = when {
                !enabled -> "Chat bloqueado"
                editing -> "${buffer}|"
                buffer.isEmpty() -> placeholder
                else -> buffer.toString()
            }
            val color = when {
                !enabled -> c.textDisabled
                buffer.isEmpty() && !editing -> c.textMuted
                else -> c.textPrimary
            }
            label.style = theme.labelStyle(FontRole.CAPTION, color)
            label.setText(display)
        }
    }
}
