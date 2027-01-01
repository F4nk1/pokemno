package com.pokemno.client.desktop

import com.badlogic.gdx.backends.lwjgl3.Lwjgl3Application
import com.badlogic.gdx.backends.lwjgl3.Lwjgl3ApplicationConfiguration
import com.badlogic.gdx.backends.lwjgl3.Lwjgl3WindowAdapter
import com.pokemno.client.gdx.PokemnoGame
import java.nio.file.Paths

fun main() {
    val storageDir = resolveDesktopStorageDir()
    val bridge = DesktopPlatformBridge(storageDir = storageDir)

    val config = Lwjgl3ApplicationConfiguration().apply {
        setTitle("Pokemno")
        setWindowedMode(1280, 720)
        setWindowSizeLimits(640, 360, -1, -1)
        useVsync(true)
        setForegroundFPS(60)
        setWindowListener(object : Lwjgl3WindowAdapter() {
            override fun focusLost() {
                bridge.onWindowFocusChanged(false)
            }

            override fun focusGained() {
                bridge.onWindowFocusChanged(true)
            }
        })
    }

    Lwjgl3Application(PokemnoGame(bridge), config)
}

private fun resolveDesktopStorageDir() =
    System.getenv("XDG_CONFIG_HOME")
        ?.takeIf { it.isNotBlank() }
        ?.let { Paths.get(it, "pokemno") }
        ?: Paths.get(System.getProperty("user.home", "."), ".pokemno")
