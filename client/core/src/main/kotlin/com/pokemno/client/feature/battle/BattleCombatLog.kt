package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Align
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme

data class BattleLogEntry(
    val turn: Int,
    val side: String, // "player" | "opponent" | "system" | "header"
    val kind: String,
    val text: String,
)

/** Pure-JVM ring-buffered battle combat history model for testing and UI rendering. */
class BattleLogHistory(private val maxEntries: Int = 80) {
    private val entries = ArrayDeque<BattleLogEntry>()
    var lastTurnRecorded: Int = 0
        private set

    fun allEntries(): List<BattleLogEntry> = entries.toList()

    fun clear() {
        entries.clear()
        lastTurnRecorded = 0
    }

    fun recordTurnHeader(turn: Int) {
        if (turn <= 0 || turn == lastTurnRecorded) return
        lastTurnRecorded = turn
        val padded = turn.toString().padStart(2, '0')
        append(BattleLogEntry(turn = turn, side = "header", kind = "turn", text = "TURNO $padded"))
    }

    fun recordBeat(beat: BattleBeat, currentTurn: Int) {
        val clean = beat.text.trim()
        if (clean.isEmpty() || beat.kind == "commit") return
        if (currentTurn > 0 && beat.kind != "intro") recordTurnHeader(currentTurn)
        val side = when (beat.side) {
            "player" -> "player"
            "opponent" -> "opponent"
            else -> "system"
        }
        val last = entries.lastOrNull()
        if (last != null && last.text == clean && last.side == side) return
        append(BattleLogEntry(turn = currentTurn, side = side, kind = beat.kind, text = clean))
    }

    fun recordSystem(text: String, turn: Int = lastTurnRecorded) {
        val clean = text.trim()
        if (clean.isEmpty()) return
        append(BattleLogEntry(turn = turn, side = "system", kind = "system", text = clean))
    }

    private fun append(entry: BattleLogEntry) {
        entries.addLast(entry)
        while (entries.size > maxEntries) entries.removeFirst()
    }
}

/**
 * Pure-JVM animator for the smooth left-panning Combat Log drawer (~0.22s ease-out cubic).
 * Slides the panel smoothly off-screen to `-panelWidth` leaving a slim flush edge tab at `x = 0`.
 */
class CombatLogDrawerAnimator(
    initialExpanded: Boolean = true,
    private val durationSec: Float = 0.22f,
) {
    var expanded: Boolean = initialExpanded
        private set
    var slideProgress: Float = if (initialExpanded) 1f else 0f
        private set

    fun toggle() {
        expanded = !expanded
    }

    fun setExpanded(open: Boolean) {
        expanded = open
    }

    fun update(delta: Float) {
        if (delta <= 0f) return
        val step = delta / durationSec.coerceAtLeast(0.05f)
        slideProgress = if (expanded) {
            (slideProgress + step).coerceAtMost(1f)
        } else {
            (slideProgress - step).coerceAtLeast(0f)
        }
    }

    fun easedProgress(): Float {
        val t = slideProgress.coerceIn(0f, 1f)
        val inv = 1f - t
        return 1f - inv * inv * inv
    }

    fun panelX(panelWidth: Float, openX: Float = 12f): Float =
        -panelWidth + (panelWidth + openX) * easedProgress()

    fun tabX(panelWidth: Float, openX: Float = 12f): Float =
        (panelX(panelWidth, openX) + panelWidth).coerceAtLeast(0f)
}

/**
 * R12: Theme-synchronized Left Combat History Drawer.
 * Smoothly pans off the left edge leaving a slim flush pull-tab at `x = 0`, triggered by its
 * top-right pixel `X` close button, the pull-tab, or the `L` hotkey.
 */
internal class BattleCombatLog(
    private val skin: Skin,
    private val uiAssets: UiAssetRegistry,
    private val audio: AudioManager,
    private val config: BattleUiConfig,
    private val keybinds: BattleKeybinds,
) {
    val history = BattleLogHistory()
    val root = Group()
    val animator = CombatLogDrawerAnimator(initialExpanded = config.combatLogOpenByDefault, durationSec = 0.22f)

    private val panelW = 258f
    private val panelH = 352f
    private val tabW = 26f
    private val tabH = 92f
    private val openX = 12f
    private val baseY = 154f

    private val panel = Table()
    private val edgeTab = Table()
    private val entriesTable = Table().apply { top().left() }
    private var scrollPane: ScrollPane? = null
    private var keyHintLabel: Label? = null

    init {
        root.setSize(1280f, 720f)
        root.touchable = Touchable.childrenOnly
        root.addActor(panel)
        root.addActor(edgeTab)
        rebuildTheme()
        applyDrawerPositions()
    }

    fun toggle() {
        animator.toggle()
        audio.playSfx("blip", 0.55f)
        applyDrawerPositions()
    }

    fun update(delta: Float) {
        val before = animator.slideProgress
        animator.update(delta)
        if (animator.slideProgress != before) {
            applyDrawerPositions()
        }
    }

    fun applyConfig() {
        rebuildTheme()
        applyDrawerPositions()
    }

    fun rebuildTheme() {
        val spec = uiAssets.themeManifest().themeById(config.effectiveCombatLogThemeId())
        val isCyber = spec.id == "cyberpunk"
        val isLight = spec.isLightLog
        val accent = Color.valueOf(spec.accentHex)

        panel.clear()
        edgeTab.clear()

        val bg = uiAssets.svgNinePatch(spec.combatLogSvg, 64, 64, spec.frameInsets)
            ?: skin.getDrawable("hud-pill")
        val tabBg = uiAssets.svgDrawable(spec.combatLogTabSvg, 20, 48)
            ?: skin.getDrawable("hud-pill")

        panel.setSize(panelW, panelH)
        panel.background = bg
        panel.pad(10f, 12f, 10f, 12f)
        panel.color.a = config.combatLogOpacity.coerceIn(0.45f, 1f)

        val header = Table()
        val headerStyle = if (isCyber) "pixel-holo-header" else "pixel-outlined"
        header.add(Label("HISTORIAL", skin, headerStyle).apply {
            color = if (isCyber) Color.WHITE else Color.valueOf(spec.headerTextHex)
        }).expandX().left()
        val keyLbl = Label("[${keybinds.shortKeycap(BattleInputAction.TOGGLE_LOG)}]", skin, if (isLight) "pixel-dark-tiny" else "pixel-tiny").apply {
            color = if (isLight) Color.valueOf(spec.mutedTextHex) else Color(0.85f, 0.90f, 0.95f, 0.80f)
        }
        keyHintLabel = keyLbl
        header.add(keyLbl).padRight(6f)
        header.add(
            BattleUiWidgets.buildHoverIconButton(
                uiAssets = uiAssets,
                audio = audio,
                idleSvg = spec.backBtnSvg,
                hoverSvg = spec.backBtnHoverSvg,
                w = 24,
                h = 20,
                onClick = { toggle() },
            ),
        ).size(26f, 22f)
        panel.add(header).expandX().fillX().padBottom(6f).row()

        panel.add(Table().apply {
            background = UiTheme.solidDrawable(Color(accent.r, accent.g, accent.b, if (isLight) 0.35f else 0.55f))
        }).expandX().fillX().height(1f).padBottom(6f).row()

        val sp = ModalChrome.scrollable(entriesTable, skin)
        scrollPane = sp
        panel.add(sp).expand().fill()

        // Slim flush pull-tab anchored to panel right edge -> lands at x = 0 when closed!
        edgeTab.setSize(tabW, tabH)
        edgeTab.background = tabBg
        edgeTab.pad(4f)
        edgeTab.touchable = Touchable.enabled
        edgeTab.color.a = config.combatLogOpacity.coerceIn(0.65f, 1f)
        val chevron = Label("▸", skin, if (isLight) "pixel-holo-header" else "pixel-outlined").apply {
            color = if (isCyber) Color.WHITE else accent
            setAlignment(Align.center)
        }
        edgeTab.add(chevron).expand().center()
        edgeTab.addListener(object : ClickListener() {
            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: com.badlogic.gdx.scenes.scene2d.Actor?) {
                if (pointer == -1) {
                    chevron.y = 2f
                    BattleUiWidgets.playHoverTick(audio)
                }
            }
            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: com.badlogic.gdx.scenes.scene2d.Actor?) {
                if (pointer == -1) chevron.y = 0f
            }
            override fun clicked(event: InputEvent?, x: Float, y: Float) = toggle()
        })

        rebuildEntries()
    }

    private fun applyDrawerPositions() {
        val px = animator.panelX(panelW, openX)
        panel.setPosition(px, baseY)
        panel.isVisible = animator.slideProgress > 0.01f
        val tx = animator.tabX(panelW, openX)
        edgeTab.setPosition(tx, baseY + (panelH - tabH) * 0.5f)
        edgeTab.isVisible = animator.slideProgress < 0.98f
    }

    fun recordBeat(beat: BattleBeat, turn: Int) {
        history.recordBeat(beat, turn)
        rebuildEntries()
    }

    fun recordSystem(text: String, turn: Int = history.lastTurnRecorded) {
        history.recordSystem(text, turn)
        rebuildEntries()
    }

    fun clear() {
        history.clear()
        rebuildEntries()
    }

    private fun rebuildEntries() {
        val spec = uiAssets.themeManifest().themeById(config.effectiveCombatLogThemeId())
        val isLight = spec.isLightLog
        val enemyCol = Color.valueOf(spec.enemyLogHex)
        val playerCol = Color.valueOf(spec.playerLogHex)
        val fieldCol = Color.valueOf(spec.fieldLogHex)
        val lineColDivider = if (isLight) Color(0.28f, 0.36f, 0.50f, 0.35f) else Color(0.85f, 0.92f, 0.95f, 0.25f)

        entriesTable.clear()
        val list = history.allEntries()
        if (list.isEmpty()) {
            entriesTable.add(Label("Sin movimientos aún.", skin, if (isLight) "pixel-dark-tiny" else "tiny").apply {
                color = if (isLight) Color.valueOf(spec.mutedTextHex) else UiTheme.textMuted
            }).left().pad(4f)
        } else {
            list.forEach { e ->
                if (e.side == "header") {
                    val divRow = Table().apply { padTop(5f).padBottom(3f) }
                    divRow.add(Table().apply { background = UiTheme.solidDrawable(lineColDivider) }).expandX().fillX().height(1f).padRight(6f)
                    divRow.add(Label(e.text, skin, if (isLight) "pixel-dark-tiny" else "pixel-tiny").apply {
                        color = if (isLight) Color.valueOf(spec.accentHex) else UiTheme.gold
                    })
                    divRow.add(Table().apply { background = UiTheme.solidDrawable(lineColDivider) }).expandX().fillX().height(1f).padLeft(6f)
                    entriesTable.add(divRow).width(220f).row()
                } else {
                    val col = when {
                        e.kind == "faint" -> if (isLight) Color.valueOf("B91C1C") else UiTheme.crimson
                        e.kind == "catch" -> if (isLight) Color.valueOf("B45309") else UiTheme.gold
                        e.side == "opponent" -> enemyCol
                        e.side == "player" -> playerCol
                        else -> fieldCol
                    }
                    val prefix = when (e.side) {
                        "player" -> "▸ "
                        "opponent" -> "◂ "
                        else -> "• "
                    }
                    val style = if (isLight) "pixel-dark-tiny" else "tiny"
                    val lbl = Label("$prefix${e.text}", skin, style).apply {
                        color = col
                        setWrap(true)
                        setAlignment(Align.left)
                    }
                    entriesTable.add(lbl).width(220f).left().padBottom(3f).row()
                }
            }
        }
        scrollPane?.let { sp ->
            sp.layout()
            sp.scrollPercentY = 1f
            sp.updateVisualScroll()
        }
    }

    fun bringToFront() {
        root.toFront()
    }
}
