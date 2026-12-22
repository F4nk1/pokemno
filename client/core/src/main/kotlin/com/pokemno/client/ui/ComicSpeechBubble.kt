package com.pokemno.client.ui

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.pokemno.client.PokemnoGame
import kotlin.math.sin

/**
 * PokeMMO-inspired comic-book white speech bubble with:
 * - Dynamic triangular pointer tail aimed directly at the speaking NPC's screen position.
 * - Paginated typewriter text synced to `game.state.textSpeed`.
 * - Animated bouncing black ▼ caret in the bottom-right corner.
 * - Optional compact dark choice menu below the bubble (e.g. Ferry Sail/Cancel).
 */
class ComicSpeechBubble(
    private val game: PokemnoGame,
    speaker: String,
    fullText: String,
    private val speakerScreenProvider: () -> Pair<Float, Float>?,
    private val choices: List<Pair<String, () -> Unit>> = emptyList(),
    private val onFinished: () -> Unit,
) : Table() {

    private val pages: List<String> = TypewriterDialogBox.paginate(fullText.trim(), 125)
    private var pageIndex: Int = 0
    private var charTimer: Float = 0f
    private var visibleChars: Int = 0
    private var arrowAnim: Float = 0f

    val bubbleCard: Table
    private val bodyLabel: Label
    private val promptLabel: Label
    private val pageBadge: Label
    private val choicesBox: Table = Table()

    init {
        setFillParent(true)
        touchable = Touchable.enabled

        bubbleCard = Table().apply {
            background = game.skin.getDrawable("comic-bubble")
            pad(16f, 24f, 14f, 24f)
            touchable = Touchable.enabled
        }

        val header = Table()
        if (speaker.isNotBlank()) {
            val tag = Table().apply {
                background = game.skin.getDrawable("steel-header")
                pad(2f, 10f, 2f, 10f)
                add(Label(speaker, game.skin, "tiny").apply { color = Color.WHITE })
            }
            header.add(tag).left()
        }
        header.add().expandX()
        pageBadge = Label("", game.skin, "paper-muted")
        header.add(pageBadge).right()
        bubbleCard.add(header).expandX().fillX().padBottom(8f).row()

        bodyLabel = Label("", game.skin, "comic").apply {
            setWrap(true)
        }
        bubbleCard.add(bodyLabel).width(640f).minHeight(48f).left().top().padBottom(4f).row()

        val footer = Table()
        footer.add(Label("E / Espacio / Clic", game.skin, "paper-muted")).left().expandX()
        promptLabel = Label("▼", game.skin, "paper-bold").apply {
            color = UiTheme.paperText
            isVisible = false
        }
        footer.add(promptLabel).right().padRight(4f)
        bubbleCard.add(footer).expandX().fillX()

        top()
        add(bubbleCard).top().padTop(68f).row()

        if (choices.isNotEmpty()) {
            choicesBox.apply {
                background = game.skin.getDrawable("popover-bg")
                pad(8f)
                isVisible = false
            }
            choices.forEach { (label, action) ->
                val btn = TextButton(label, game.skin, "popover-row")
                btn.addListener(object : ClickListener() {
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        event?.stop()
                        game.audio.playSfx("blip", 0.75f)
                        action()
                    }
                })
                choicesBox.add(btn).width(240f).height(34f).padBottom(4f).row()
            }
            add(choicesBox).top().padTop(22f)
        }

        addListener(object : ClickListener() {
            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                if (choices.isNotEmpty() && choicesBox.isVisible) return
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
        val done = visibleChars >= cur.length
        promptLabel.isVisible = done && choices.isEmpty()
        if (done && pageIndex == pages.lastIndex && choices.isNotEmpty()) {
            choicesBox.isVisible = true
        }
        pageBadge.setText(if (pages.size > 1) "${pageIndex + 1} / ${pages.size}" else "")
    }

    private fun currentPageText(): String = pages.getOrElse(pageIndex) { "" }

    private fun charsPerSecond(): Float = when (game.state.textSpeed) {
        "medium" -> 32f
        "instant" -> 9999f
        else -> 72f
    }

    override fun act(delta: Float) {
        super.act(delta)
        arrowAnim += delta
        val cur = currentPageText()
        if (visibleChars < cur.length) {
            charTimer += delta * charsPerSecond()
            val add = charTimer.toInt()
            if (add > 0) {
                charTimer -= add
                visibleChars = (visibleChars + add).coerceAtMost(cur.length)
                bodyLabel.setText(cur.substring(0, visibleChars))
                if (visibleChars >= cur.length) {
                    if (pageIndex == pages.lastIndex && choices.isNotEmpty()) {
                        choicesBox.isVisible = true
                    } else {
                        promptLabel.isVisible = true
                    }
                }
            }
        } else if (choices.isEmpty() || pageIndex < pages.lastIndex) {
            promptLabel.isVisible = true
            val pulse = 0.55f + 0.45f * ((sin(arrowAnim * 8f) + 1f) * 0.5f)
            promptLabel.color = Color(UiTheme.paperText.r, UiTheme.paperText.g, UiTheme.paperText.b, pulse)
        }
    }

    fun advanceOrComplete() {
        val cur = currentPageText()
        if (visibleChars < cur.length) {
            visibleChars = cur.length
            bodyLabel.setText(cur)
            if (pageIndex == pages.lastIndex && choices.isNotEmpty()) {
                choicesBox.isVisible = true
            } else {
                promptLabel.isVisible = true
            }
            return
        }
        if (pageIndex + 1 < pages.size) {
            game.audio.playSfx("blip", 0.7f)
            startPage(pageIndex + 1)
        } else if (choices.isEmpty()) {
            game.audio.playSfx("blip", 0.7f)
            onFinished()
        }
    }

    /**
     * Draws the dynamic comic speech tail triangle connecting the bottom of `bubbleCard`
     * straight down toward the speaking NPC's projected HUD screen coordinates.
     */
    fun renderTail(shapeRenderer: ShapeRenderer) {
        val target = speakerScreenProvider() ?: return
        val bx = bubbleCard.x
        val by = bubbleCard.y
        val bw = bubbleCard.width
        if (bw <= 10f) return

        val (txRaw, tyRaw) = target
        // Only draw tail if speaker is below the bubble
        if (tyRaw >= by - 4f) return
        val tipX = txRaw.coerceIn(bx + 28f, bx + bw - 28f)
        val tipY = tyRaw.coerceIn(40f, by - 14f)
        val baseCenterX = tipX.coerceIn(bx + 54f, bx + bw - 54f)
        val baseLeftX = baseCenterX - 18f
        val baseRightX = baseCenterX + 18f
        val baseY = by + 4f

        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        // Subtle dark border outline behind tail
        shapeRenderer.color = Color(0.15f, 0.18f, 0.22f, 0.35f)
        shapeRenderer.triangle(baseLeftX - 2f, baseY, baseRightX + 2f, baseY, tipX, tipY - 3f)
        // Crisp pure white comic tail fill
        shapeRenderer.color = Color(0.99f, 0.99f, 1f, 0.98f)
        shapeRenderer.triangle(baseLeftX, baseY, baseRightX, baseY, tipX, tipY)
        shapeRenderer.end()
    }
}
