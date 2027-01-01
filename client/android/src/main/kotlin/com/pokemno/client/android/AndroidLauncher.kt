package com.pokemno.client.android

import android.os.Bundle
import com.badlogic.gdx.backends.android.AndroidApplication
import com.badlogic.gdx.backends.android.AndroidApplicationConfiguration
import com.pokemno.client.gdx.PokemnoGame

class AndroidLauncher : AndroidApplication() {

    private lateinit var platformBridge: AndroidPlatformBridge

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        platformBridge = AndroidPlatformBridge(this)
        val config = AndroidApplicationConfiguration().apply {
            useAccelerometer = false
            useCompass = false
            useGyroscope = false
            useImmersiveMode = false
        }

        val gameView = initializeForView(PokemnoGame(platformBridge), config)
        setContentView(gameView)
        platformBridge.attachInsetsListener(window.decorView)
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (::platformBridge.isInitialized) {
            platformBridge.onWindowFocusChanged(hasFocus)
        }
    }
}
