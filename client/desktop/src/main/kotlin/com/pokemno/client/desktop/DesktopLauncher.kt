package com.pokemno.client.desktop

import com.badlogic.gdx.backends.lwjgl3.Lwjgl3Application
import com.badlogic.gdx.backends.lwjgl3.Lwjgl3ApplicationConfiguration
import com.badlogic.gdx.backends.lwjgl3.Lwjgl3WindowAdapter
import com.pokemno.client.gdx.PokemnoGame
import java.nio.file.Files
import java.nio.file.Paths

fun main(args: Array<String>) {
    val argMap = args
        .filter { it.startsWith("--") }
        .associate { raw ->
            val clean = raw.removePrefix("--")
            val eq = clean.indexOf('=')
            if (eq >= 0) clean.substring(0, eq) to clean.substring(eq + 1) else clean to "true"
        }

    val screen = argMap["screen"] ?: "login"
    val width = argMap["width"]?.toIntOrNull()?.coerceIn(640, 3840) ?: 1280
    val height = argMap["height"]?.toIntOrNull()?.coerceIn(360, 2160) ?: 720
    val captureDir = argMap["capture-dir"]?.let { Paths.get(it) }?.also { Files.createDirectories(it) }
    val captureTag = argMap["capture-tag"] ?: "hud"
    val emptyList = argMap["empty-list"] == "true"
    val collapsedChat = argMap["collapsed-chat"] == "true"
    val chatOpen = argMap["chat-open"] == "true"
    val popup = argMap["popup"] ?: ""
    val longText = argMap["long-text"] == "true"
    val tooltip = argMap["tooltip"] ?: ""

    val storageDir = resolveDesktopStorageDir()
    val bridge = DesktopPlatformBridge(storageDir = storageDir)

    val config = Lwjgl3ApplicationConfiguration().apply {
        setTitle("Pokemno")
        setWindowedMode(width, height)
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

    Lwjgl3Application(
        PokemnoGame(
            platformBridge = bridge,
            initialScreen = screen,
            captureDir = captureDir,
            captureTag = captureTag,
            captureWidth = argMap["width"]?.toIntOrNull() ?: 0,
            captureHeight = argMap["height"]?.toIntOrNull() ?: 0,
            captureEmptyList = emptyList,
            captureCollapsedChat = collapsedChat,
            captureChatOpen = chatOpen,
            capturePopup = popup,
            captureLongText = longText,
            captureTooltip = tooltip,
        ),
        config,
    )
}

private fun resolveDesktopStorageDir() =
    System.getenv("XDG_CONFIG_HOME")
        ?.takeIf { it.isNotBlank() }
        ?.let { Paths.get(it, "pokemno") }
        ?: Paths.get(System.getProperty("user.home", "."), ".pokemno")
