package com.pokemno.client.desktop

import com.badlogic.gdx.backends.lwjgl3.Lwjgl3Application
import com.badlogic.gdx.backends.lwjgl3.Lwjgl3ApplicationConfiguration
import com.pokemno.client.app.AutoLaunchConfig
import com.pokemno.client.app.PokemnoGame

fun main(args: Array<String>) {
    fun arg(name: String): String? =
        args.firstOrNull { it.startsWith("--$name=") }?.removePrefix("--$name=")

    val serverUrl = arg("server")
        ?: System.getenv("POKEMNO_SERVER_URL")
        ?: "http://127.0.0.1:8080"
    val title = arg("title") ?: "PokeMNO — Hoenn Vertical Slice (Kotlin + libGDX)"
    val width = arg("width")?.toIntOrNull()?.coerceIn(640, 2560) ?: 1280
    val height = arg("height")?.toIntOrNull()?.coerceIn(360, 1440) ?: 720
    val posX = arg("x")?.toIntOrNull()
    val posY = arg("y")?.toIntOrNull()
    val startMuted = args.contains("--mute")

    val autoUser = arg("user")?.trim().orEmpty()
    val autoPass = arg("pass").orEmpty()
    val autoRoom = arg("room")?.trim().orEmpty()
    val autoSeed = arg("seed")?.trim().orEmpty().ifBlank { "DEMO2026" }
    val demoRole = arg("demo")?.toIntOrNull() ?: 0
    val autoLaunch = if (autoUser.length >= 3 && autoPass.length >= 6 && autoRoom.length >= 2) {
        AutoLaunchConfig(
            username = autoUser,
            password = autoPass,
            roomName = autoRoom,
            seed = autoSeed,
            demoRole = demoRole,
        )
    } else {
        null
    }

    val config = Lwjgl3ApplicationConfiguration().apply {
        setTitle(title)
        setWindowedMode(width, height)
        if (posX != null && posY != null) setWindowPosition(posX, posY)
        useVsync(true)
        setForegroundFPS(60)
    }
    Lwjgl3Application(
        PokemnoGame(
            defaultServerUrl = serverUrl,
            isMobile = false,
            initialMuted = startMuted,
            autoLaunch = autoLaunch,
        ),
        config,
    )
}
