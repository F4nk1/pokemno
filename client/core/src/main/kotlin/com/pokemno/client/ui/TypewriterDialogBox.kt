package com.pokemno.client.ui

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.pokemno.client.PokemnoGame
import kotlin.math.sin

/**
 * Classic Pokémon Emerald-style paginated typewriter dialog box.
 * - Speeds match `game.state.textSpeed`: "medium" (~32 cps), "fast" (~68 cps), "instant".
 * - Splits long text into comfortable pages at word boundaries.
 * - Animated bouncing "▼" prompt when waiting for confirmation.
 * - First press while typing reveals the full current page; next press advances page or closes.
 */
class TypewriterDialogBox(
    private val game: PokemnoGame,
    speaker: String,
    fullText: String,
    isMobile: Boolean,
    private val onFinished: () -> Unit,
) : Table() {

    private val pages: List<String> = paginate(fullText.trim(), 135)
    private var pageIndex: Int = 0
    private var charTimer: Float = 0f
    private var visibleChars: Int = 0
    private var arrowAnim: Float = 0f

    private val bodyLabel: Label
    private val promptLabel: Label
    private val pageBadge: Label

    init {
        setFillParent(true)
        touchable = Touchable.enabled

        val box = Table().apply {
            background = game.skin.getDrawable("panel")
            pad(16f, 22f, 14f, 22f)
            touchable = Touchable.enabled
        }

        val top = Table()
        top.add(Label(speaker.ifBlank { "Aviso" }, game.skin, "medium").apply {
            color = UiTheme.accentHover
        }).left().expandX()
        pageBadge = Label("", game.skin, "tiny").apply { color = UiTheme.textMuted }
        top.add(pageBadge).right()
        box.add(top).expandX().fillX().padBottom(8f).row()

        bodyLabel = Label("", game.skin).apply {
            setWrap(true)
        }
        box.add(bodyLabel).width(620f).minHeight(52f).left().top().padBottom(6f).row()

        val footer = Table()
        footer.add(Label("E / Espacio / Clic para continuar", game.skin, "tiny").apply {
            color = Color(0.65f, 0.72f, 0.80f, 0.75f)
        }).left().expandX()
        promptLabel = Label("▼", game.skin, "medium").apply {
            color = UiTheme.gold
            isVisible = false
        }
        footer.add(promptLabel).right().padRight(4f)
        box.add(footer).expandX().fillX()

        add(box).bottom().padBottom(if (isMobile) 24f else 46f)

        addListener(object : ClickListener() {
            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                advanceOrComplete()
            }
        })

        startPage(0)
    }

    private fun startPage(idx: Int) {
        pageIndex = idx
        charTimer = 0f
        val cur = currentPageText()
        visibleChars = if (game.state.textSpeed == "instant") cur.length else 0
        bodyLabel.setText(cur.substring(0, visibleChars))
        promptLabel.isVisible = visibleChars >= cur.length
        pageBadge.setText(if (pages.size > 1) "${pageIndex + 1} / ${pages.size}" else "")
    }

    private fun currentPageText(): String = pages.getOrElse(pageIndex) { "" }

    private fun charsPerSecond(): Float = when (game.state.textSpeed) {
        "medium" -> 32f
        "instant" -> 9999f
        else -> 68f
    }

    override fun act(delta: Float) {
        super.act(delta)
        arrowAnim += delta
        val cur = currentPageText()
        if (visibleChars < cur.length) {
            val cps = charsPerSecond()
            charTimer += delta * cps
            val add = charTimer.toInt()
            if (add > 0) {
                charTimer -= add
                visibleChars = (visibleChars + add).coerceAtMost(cur.length)
                bodyLabel.setText(cur.substring(0, visibleChars))
                if (visibleChars >= cur.length) {
                    promptLabel.isVisible = true
                }
            }
        } else {
            promptLabel.isVisible = true
            val bob = sin(arrowAnim * 7.5f) * 3.5f
            promptLabel.setPosition(promptLabel.x, promptLabel.y) // keep layout; tint pulse for crisp visibility
            promptLabel.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, 0.65f + 0.35f * ((bob + 3.5f) / 7f))
        }
    }

    fun advanceOrComplete() {
        val cur = currentPageText()
        if (visibleChars < cur.length) {
            visibleChars = cur.length
            bodyLabel.setText(cur)
            promptLabel.isVisible = true
            return
        }
        game.audio.playSfx("blip", 0.7f)
        if (pageIndex + 1 < pages.size) {
            startPage(pageIndex + 1)
        } else {
            onFinished()
        }
    }

    companion object {
        fun paginate(text: String, maxCharsPerPage: Int): List<String> {
            if (text.isBlank()) return listOf("")
            val explicit = text.split("\n\n").map { it.trim() }.filter { it.isNotEmpty() }
            val result = mutableListOf<String>()
            for (para in explicit) {
                if (para.length <= maxCharsPerPage) {
                    result.add(para)
                    continue
                }
                val words = para.split(Regex("\\s+"))
                val buf = StringBuilder()
                for (w in words) {
                    if (buf.isNotEmpty() && buf.length + 1 + w.length > maxCharsPerPage) {
                        result.add(buf.toString())
                        buf.clear()
                    }
                    if (buf.isNotEmpty()) buf.append(' ')
                    buf.append(w)
                }
                if (buf.isNotEmpty()) result.add(buf.toString())
            }
            return if (result.isEmpty()) listOf(text) else result
        }
    }
}
