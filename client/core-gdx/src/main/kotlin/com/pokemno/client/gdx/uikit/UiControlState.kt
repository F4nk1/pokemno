package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.pokemno.client.focus.FocusRect

/**
 * Canonical 5 interactive visual states shared across every base UI component.
 */
enum class UiControlState {
    NORMAL,
    HOVER,
    PRESSED,
    SELECTED,
    DISABLED,
}

/**
 * Single shared focus-bounds projector (eliminates duplicated stage coordinate math across widgets).
 */
object FocusBoundsHelper {
    fun compute(actor: Actor, tmp: Vector2): FocusRect {
        tmp.set(0f, 0f)
        actor.localToStageCoordinates(tmp)
        val stageHeight = actor.stage?.height ?: 0f
        return FocusRect(
            x = tmp.x,
            y = (stageHeight - (tmp.y + actor.height)).coerceAtLeast(0f),
            width = actor.width,
            height = actor.height,
        )
    }
}
