package com.pokemno.client.gdx

import com.badlogic.gdx.ApplicationAdapter
import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.GL20
import com.pokemno.client.platform.PlatformBridge

/**
 * Minimal LibGDX entrypoint established in Foundation 1.
 * Receives its PlatformBridge explicitly via constructor (no mutable globals).
 */
class PokemnoGame(
    val platformBridge: PlatformBridge,
) : ApplicationAdapter() {

    override fun create() {
        Gdx.app.log(
            TAG,
            "Initialized PokemnoGame on ${platformBridge.deviceProfile.platform} " +
                "(${platformBridge.deviceProfile.formFactor}, density=${platformBridge.deviceProfile.densityScale})",
        )
    }

    override fun render() {
        @Suppress("UNUSED_VARIABLE")
        val clampedDelta = Gdx.graphics.deltaTime.coerceIn(0f, MAX_DELTA_SECONDS)
        Gdx.gl.glClearColor(0.08f, 0.10f, 0.14f, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)
    }

    companion object {
        private const val TAG = "PokemnoGame"
        private const val MAX_DELTA_SECONDS = 0.1f
    }
}
