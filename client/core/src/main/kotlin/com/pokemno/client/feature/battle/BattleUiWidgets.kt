package com.pokemno.client.feature.battle

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.scenes.scene2d.utils.Drawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme

/**
 * Shared Battle UI widgets enforcing:
 * - Single canonical 2:1 PBH pixel Type Badge across HUD cards, move buttons, tooltips, and party UI.
 * - Pixel-outlined HP bar supporting both Cyberpunk red-to-emerald gradient and classic threshold styles.
 * - Zero-rebuild hover interaction (bg swap + 2px upward visual lift + chevron + rate-limited tick SFX).
 */
internal object BattleUiWidgets {
    private var lastHoverTickMs: Long = 0L

    fun playHoverTick(audio: AudioManager) {
        val now = System.currentTimeMillis()
        if (now - lastHoverTickMs < 60L) return
        lastHoverTickMs = now
        audio.playSfx("blip", 0.22f)
    }

    /** Canonical 2:1 Spanish PBH pixel Type Badge (36x18 compact / 40x20 standard). */
    fun typeBadge(skin: Skin, typeEs: String, compact: Boolean = false): Actor {
        val w = if (compact) 36f else 40f
        val h = if (compact) 18f else 20f
        val tex = UiTheme.typeBadgeTexture(typeEs)
        return if (tex != null) {
            Table().apply {
                add(Image(tex).apply { setScaling(Scaling.stretch) }).size(w, h)
            }
        } else {
            Table().apply {
                background = UiTheme.roundedPanel(UiTheme.typeColor(typeEs), Color.valueOf("1F1B18"), 2, 1)
                add(Label(typeEs.take(6).uppercase(), skin, "pixel-tiny").apply { color = Color.WHITE })
            }.also { it.setSize(w, h) }
        }
    }

    /**
     * Pixel-outlined HP bar.
     * - When [gradientStyle] is true (Cyberpunk Holo), crops a red -> mint -> emerald gradient texture.
     * - When false (Classic / Phone / Techglass), renders green/amber/red threshold fill with highlight stripe.
     */
    fun hpBar(
        ratio: Float,
        width: Float,
        height: Float,
        gradientStyle: Boolean,
        uiAssets: UiAssetRegistry,
    ): Table {
        val clamped = ratio.coerceIn(0f, 1f)
        val innerW = (width - 2f).coerceAtLeast(1f)
        val innerH = (height - 2f).coerceAtLeast(1f)
        val fillW = innerW * clamped

        val outer = Table().apply {
            background = UiTheme.solidDrawable(Color.valueOf("1A202C"))
            pad(1f)
        }
        val track = Table().apply {
            background = UiTheme.solidDrawable(if (gradientStyle) Color.valueOf("DCECF5") else Color(0.08f, 0.10f, 0.12f, 0.94f))
        }
        if (fillW > 0.5f) {
            if (gradientStyle) {
                val gradTex = uiAssets.hpGradientTexture()
                if (gradTex != null) {
                    val regionW = (gradTex.width * clamped).toInt().coerceIn(1, gradTex.width)
                    val region = TextureRegion(gradTex, 0, 0, regionW, gradTex.height)
                    track.add(Image(region).apply { setScaling(Scaling.stretch) }).size(fillW, innerH)
                } else {
                    track.add(Table().apply { background = UiTheme.solidDrawable(UiTheme.hpColor(clamped)) }).size(fillW, innerH)
                }
            } else {
                val col = UiTheme.hpColor(clamped)
                val bar = Table().apply { background = UiTheme.solidDrawable(col) }
                bar.add(Table().apply {
                    background = UiTheme.solidDrawable(Color(col.r + (1f - col.r) * 0.25f, col.g + (1f - col.g) * 0.25f, col.b + (1f - col.b) * 0.25f, 1f))
                }).expandX().fillX().height(1.5f).row()
                bar.add().expand()
                track.add(bar).size(fillW, innerH)
            }
        }
        if (innerW - fillW > 0f) track.add().size(innerW - fillW, innerH)
        outer.add(track).size(innerW, innerH)
        return outer
    }

    /**
     * Wraps a visual button [card] in a zero-jitter hover slot that lifts [card] up by 2px
     * and swaps `idleBg <-> hoverBg` on mouse enter/exit without fighting parent Table layout!
     */
    fun attachHoverFx(
        card: Table,
        audio: AudioManager,
        idleBg: Drawable,
        hoverBg: Drawable,
        disabled: Boolean = false,
        initiallyFocused: Boolean = false,
        chevron: Label? = null,
        onEnter: () -> Unit = {},
        onExit: (Actor?) -> Unit = {},
        onClick: () -> Unit = {},
    ): Table {
        val baseY = 0f
        val liftY = 2f
        val slot = Table().apply {
            touchable = Touchable.enabled
        }
        slot.add(card).expand().fill()

        fun applyVisual(active: Boolean) {
            card.background = if (active && !disabled) hoverBg else idleBg
            card.y = if (active && !disabled) baseY + liftY else baseY
            chevron?.isVisible = active && !disabled
        }
        applyVisual(initiallyFocused)

        slot.addListener(object : ClickListener() {
            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    if (!disabled) {
                        applyVisual(true)
                        playHoverTick(audio)
                    }
                    onEnter()
                }
            }

            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(slot))) {
                    applyVisual(false)
                    onExit(toActor)
                }
            }

            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                if (disabled) return
                onClick()
            }
        })
        return slot
    }

    /** Adds hover swap + subtle 2px lift + tick SFX to a standalone pixel [Image] icon button (e.g. Back X / Config Gear). */
    fun buildHoverIconButton(
        uiAssets: UiAssetRegistry,
        audio: AudioManager,
        idleSvg: String,
        hoverSvg: String,
        w: Int,
        h: Int,
        onHoverEnter: (Actor) -> Unit = {},
        onHoverExit: (Actor) -> Unit = {},
        onClick: () -> Unit,
    ): Table {
        val idle = uiAssets.svgDrawable(idleSvg, w, h)
        val hover = uiAssets.svgDrawable(hoverSvg, w, h) ?: idle
        val img = if (idle != null) Image(idle).apply { setScaling(Scaling.fit) } else Image()
        val holder = Table().apply {
            touchable = Touchable.enabled
            add(img).expand().fill()
        }
        holder.addListener(object : ClickListener() {
            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    if (hover != null) img.drawable = hover
                    img.y = 2f
                    playHoverTick(audio)
                    onHoverEnter(holder)
                }
            }
            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(holder))) {
                    if (idle != null) img.drawable = idle
                    img.y = 0f
                    onHoverExit(holder)
                }
            }
            override fun clicked(event: InputEvent?, x: Float, y: Float) = onClick()
        })
        return holder
    }
}
