package com.pokemno.client.settings

import com.pokemno.client.constants.GameConstants
import com.pokemno.client.constants.OptionsBattleStyle
import com.pokemno.client.constants.OptionsSound
import com.pokemno.client.constants.OptionsTextSpeed
import com.pokemno.client.input.InputPreset
import com.pokemno.client.input.MenuRepeatSpeed
import com.pokemno.client.input.PromptGlyphStyle
import com.pokemno.client.input.RunInputMode
import com.pokemno.client.platform.PlatformKind
import com.pokemno.client.platform.WindowMode

/**
 * Single declarative catalog of all settings across the 8 MMO categories.
 * Drives dynamic UI generation in Foundation 4, platform filtering, search, and per-category resets.
 */
object SettingsRegistry {

    val allDescriptors: List<SettingDescriptor> = listOf(
        // 1. Interface & Typography
        SettingDescriptor(
            id = "ui.fontFamily",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Tipografía",
            descriptionEs = "Cambia en vivo entre fuente Pixel clásica, Sans limpia o Alta legibilidad.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(FontFamilyPreset.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "ui.scale",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Escala de interfaz",
            descriptionEs = "Ajusta el tamaño general de ventanas, botones y paneles en vivo.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.FloatRange(0.80f, 1.60f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "ui.fontScale",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Tamaño de texto (UI)",
            descriptionEs = "Escala independiente para menús y botones.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.FloatRange(0.80f, 1.60f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "ui.dialogueFontScale",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Tamaño de texto (Diálogos)",
            descriptionEs = "Escala independiente para cajas de diálogo y combate.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.FloatRange(0.80f, 1.60f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "ui.chatFontScale",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Tamaño de texto (Chat)",
            descriptionEs = "Escala independiente para la ventana de chat MMO.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.FloatRange(0.80f, 1.60f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "ui.theme",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Tema visual",
            descriptionEs = "Oscuro, Claro, Clásico Emerald o Alto contraste.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(ThemePreset.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "ui.windowFrameType",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Marco de diálogo (PBH)",
            descriptionEs = "Elige cualquiera de los 20 marcos decorativos originales.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.IntRange(0, GameConstants.WINDOW_FRAME_COUNT - 1, 1),
        ),
        SettingDescriptor(
            id = "ui.hudEditor",
            category = SettingCategory.INTERFACE_AND_TYPOGRAPHY,
            labelEs = "Editor de HUD / Controles",
            descriptionEs = "Reposiciona, escala o ajusta opacidad de módulos HUD y D-Pad.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.HudLayoutEditorAction,
        ),

        // 2. Display & Performance
        SettingDescriptor(
            id = "display.windowMode",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Modo de ventana",
            descriptionEs = "Ventana, Sin bordes o Pantalla completa (con confirmación 10 s).",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Choice(WindowMode.entries.map { it.name }),
            platformFilter = SettingPlatformFilter.DESKTOP_ONLY,
            applyMode = SettingApplyMode.CONFIRM_WITH_REVERT,
        ),
        SettingDescriptor(
            id = "display.vsync",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Sincronización vertical (VSync)",
            descriptionEs = "Evita desgarro de imagen en PC.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Toggle,
            platformFilter = SettingPlatformFilter.DESKTOP_ONLY,
        ),
        SettingDescriptor(
            id = "display.fpsLimit",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Límite de FPS",
            descriptionEs = "Tope de cuadros por segundo (0 = sin límite).",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.IntRange(0, 240, 30, " FPS"),
            platformFilter = SettingPlatformFilter.DESKTOP_ONLY,
        ),
        SettingDescriptor(
            id = "display.mobileBatteryProfile",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Perfil de batería",
            descriptionEs = "30 FPS ahorro de batería o 60 FPS fluido.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Choice(MobileBatteryProfile.entries.map { it.name }),
            platformFilter = SettingPlatformFilter.MOBILE_ONLY,
        ),
        SettingDescriptor(
            id = "display.keepScreenOn",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Mantener pantalla encendida",
            descriptionEs = "Evita el apagado automático mientras juegas en móvil.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Toggle,
            platformFilter = SettingPlatformFilter.MOBILE_ONLY,
        ),
        SettingDescriptor(
            id = "display.worldIntegerZoom",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Zoom del mundo",
            descriptionEs = "0 = Automático; 2x–4x pixel-perfect entero.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.IntRange(0, 4, 1, "x"),
        ),
        SettingDescriptor(
            id = "display.maxVisiblePlayers",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Límite de jugadores visibles",
            descriptionEs = "Controla la densidad en zonas MMO concurridas.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.IntRange(5, 150, 5),
        ),
        SettingDescriptor(
            id = "display.showOtherFollowers",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Mostrar seguidores ajenos",
            descriptionEs = "Oculta Pokémon acompañantes de otros jugadores para ganar rendimiento.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Toggle,
        ),
        SettingDescriptor(
            id = "display.nameplates",
            category = SettingCategory.DISPLAY_AND_PERFORMANCE,
            labelEs = "Etiquetas de nombre",
            descriptionEs = "Mostrar nombres sobre otros jugadores.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Choice(NameplateVisibility.entries.map { it.name }),
        ),

        // 3. Audio
        SettingDescriptor(
            id = "audio.master",
            category = SettingCategory.AUDIO,
            labelEs = "Volumen maestro",
            descriptionEs = "Control general de salida de audio.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.FloatRange(0f, 1f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "audio.bgm",
            category = SettingCategory.AUDIO,
            labelEs = "Música (BGM)",
            descriptionEs = "Volumen de música de rutas, ciudades y combates.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.FloatRange(0f, 1f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "audio.sfx",
            category = SettingCategory.AUDIO,
            labelEs = "Efectos (SFX)",
            descriptionEs = "Volumen de efectos de mundo y combate.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.FloatRange(0f, 1f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "audio.cries",
            category = SettingCategory.AUDIO,
            labelEs = "Gritos Pokémon",
            descriptionEs = "Volumen independiente para gritos de especies.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.FloatRange(0f, 1f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "audio.ui",
            category = SettingCategory.AUDIO,
            labelEs = "Sonidos de interfaz",
            descriptionEs = "Clicks de cursor, confirmación y cancelación en menús.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.FloatRange(0f, 1f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "audio.mmoAlerts",
            category = SettingCategory.AUDIO,
            labelEs = "Alertas MMO",
            descriptionEs = "Susurros, solicitudes de duelo e intercambio.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.FloatRange(0f, 1f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "audio.muteWhenUnfocused",
            category = SettingCategory.AUDIO,
            labelEs = "Silenciar en segundo plano",
            descriptionEs = "Silencia el cliente al cambiar de ventana (Alt+Tab).",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Toggle,
            platformFilter = SettingPlatformFilter.DESKTOP_ONLY,
        ),
        SettingDescriptor(
            id = "audio.output",
            category = SettingCategory.AUDIO,
            labelEs = "Salida de sonido (PBH)",
            descriptionEs = "Estéreo o Mono.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Choice(OptionsSound.entries.map { it.name }),
        ),

        // 4. Controls & Input
        SettingDescriptor(
            id = "controls.preset",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "Esquema rápido de teclado",
            descriptionEs = "Flechas + Z/X o WASD + Enter/Esc.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(InputPreset.entries.map { it.name }),
            platformFilter = SettingPlatformFilter.DESKTOP_ONLY,
        ),
        SettingDescriptor(
            id = "controls.bindings",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "Remapear teclas y mando",
            descriptionEs = "Configura cada acción con detección automática de conflictos.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.KeyBindingMatrix,
        ),
        SettingDescriptor(
            id = "controls.runMode",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "Modo correr",
            descriptionEs = "Mantener presionado o alternar con un toque (Toggle).",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(RunInputMode.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "controls.repeatSpeed",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "Velocidad de cursor en listas",
            descriptionEs = "Cadencia al mantener presionada una dirección en menús largos.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(MenuRepeatSpeed.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "controls.promptGlyphs",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "Iconos de botones en pantalla",
            descriptionEs = "Detección automática o forzar estilo Teclado/Xbox/PS/Switch.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Choice(PromptGlyphStyle.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "controls.mobileDpadMode",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "D-Pad virtual",
            descriptionEs = "Cruceta fija en esquina o flotante bajo el pulgar.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Choice(MobileDpadMode.entries.map { it.name }),
            platformFilter = SettingPlatformFilter.MOBILE_ONLY,
        ),
        SettingDescriptor(
            id = "controls.mobileLeftHanded",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "Modo zurdo",
            descriptionEs = "Intercambia D-Pad y botones de acción de lado.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Toggle,
            platformFilter = SettingPlatformFilter.MOBILE_ONLY,
        ),
        SettingDescriptor(
            id = "controls.haptics",
            category = SettingCategory.CONTROLS_AND_INPUT,
            labelEs = "Vibración háptica",
            descriptionEs = "Respuesta táctil ligera al pulsar botones y navegar.",
            scope = SettingScope.DEVICE_LOCAL,
            valueKind = SettingValueKind.Toggle,
            platformFilter = SettingPlatformFilter.MOBILE_ONLY,
        ),

        // 5. Gameplay & Battle
        SettingDescriptor(
            id = "gameplay.textSpeed",
            category = SettingCategory.GAMEPLAY_AND_BATTLE,
            labelEs = "Velocidad de texto (PBH)",
            descriptionEs = "Lento, Medio, Rápido o Instantáneo.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(OptionsTextSpeed.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "gameplay.battleAnimations",
            category = SettingCategory.GAMEPLAY_AND_BATTLE,
            labelEs = "Animaciones de combate (PBH)",
            descriptionEs = "Activa o desactiva las animaciones de ataques.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Toggle,
        ),
        SettingDescriptor(
            id = "gameplay.battleStyle",
            category = SettingCategory.GAMEPLAY_AND_BATTLE,
            labelEs = "Estilo de combate (PBH)",
            descriptionEs = "Cambiar o Mantener (cuando el modo de servidor lo permite).",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(OptionsBattleStyle.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "gameplay.confirmFleeShiny",
            category = SettingCategory.GAMEPLAY_AND_BATTLE,
            labelEs = "Confirmar huir de Shiny",
            descriptionEs = "Muestra aviso de seguridad antes de escapar de un Pokémon variocolor.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Toggle,
        ),
        SettingDescriptor(
            id = "gameplay.rememberBattleCursor",
            category = SettingCategory.GAMEPLAY_AND_BATTLE,
            labelEs = "Recordar cursor en combate",
            descriptionEs = "Mantiene seleccionado el último movimiento usado.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Toggle,
        ),

        // 6. Social, Chat & Privacy
        SettingDescriptor(
            id = "social.chatOpacity",
            category = SettingCategory.SOCIAL_CHAT_PRIVACY,
            labelEs = "Opacidad del chat",
            descriptionEs = "Transparencia del panel de chat sobre el mundo.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.FloatRange(0.20f, 1.0f, 0.05f, "%"),
        ),
        SettingDescriptor(
            id = "social.duelRequests",
            category = SettingCategory.SOCIAL_CHAT_PRIVACY,
            labelEs = "Solicitudes de duelo",
            descriptionEs = "Todos, Solo amigos o Bloquear.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(RequestPermission.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "social.tradeRequests",
            category = SettingCategory.SOCIAL_CHAT_PRIVACY,
            labelEs = "Solicitudes de intercambio",
            descriptionEs = "Todos, Solo amigos o Bloquear.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(RequestPermission.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "social.streamerMode",
            category = SettingCategory.SOCIAL_CHAT_PRIVACY,
            labelEs = "Modo Streamer / Privacidad",
            descriptionEs = "Oculta popups de solicitudes y datos sensibles en pantalla.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Toggle,
        ),

        // 7. Accessibility
        SettingDescriptor(
            id = "accessibility.colorblindMode",
            category = SettingCategory.ACCESSIBILITY,
            labelEs = "Modo daltonismo",
            descriptionEs = "Protanopía, Deuteranopía o Tritanopía (sumado a iconos redundantes).",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(ColorblindMode.entries.map { it.name }),
        ),
        SettingDescriptor(
            id = "accessibility.reduceMotion",
            category = SettingCategory.ACCESSIBILITY,
            labelEs = "Reducir movimiento y destellos",
            descriptionEs = "Desactiva sacudidas de cámara y destellos intensos.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Toggle,
        ),
        SettingDescriptor(
            id = "accessibility.highContrastFocus",
            category = SettingCategory.ACCESSIBILITY,
            labelEs = "Foco de alto contraste",
            descriptionEs = "Resalta con mayor grosor y contraste el elemento enfocado con teclado/mando.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Toggle,
        ),
        SettingDescriptor(
            id = "accessibility.singleTapHoldAssist",
            category = SettingCategory.ACCESSIBILITY,
            labelEs = "Asistencia de toque único",
            descriptionEs = "Convierte acciones de mantener presionado en toques simples.",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Toggle,
        ),

        // 8. Language & System
        SettingDescriptor(
            id = "system.language",
            category = SettingCategory.LANGUAGE_AND_SYSTEM,
            labelEs = "Idioma",
            descriptionEs = "Idioma de interfaz y diálogos (data/i18n/).",
            scope = SettingScope.ACCOUNT_SYNC,
            valueKind = SettingValueKind.Choice(listOf("es")),
        ),
    )

    fun forCategory(category: SettingCategory, platform: PlatformKind): List<SettingDescriptor> =
        allDescriptors.filter { it.category == category && it.platformFilter.appliesTo(platform) }

    fun search(query: String, platform: PlatformKind): List<SettingDescriptor> {
        val needle = query.trim().lowercase()
        if (needle.isEmpty()) return allDescriptors.filter { it.platformFilter.appliesTo(platform) }
        return allDescriptors.filter { d ->
            d.platformFilter.appliesTo(platform) && (
                d.labelEs.lowercase().contains(needle) ||
                    d.descriptionEs.lowercase().contains(needle) ||
                    d.id.lowercase().contains(needle)
                )
        }
    }

    fun resetCategory(current: ClientSettings, category: SettingCategory): ClientSettings {
        val defaultDevice = DeviceSettings()
        val defaultAccount = AccountSettings()
        return when (category) {
            SettingCategory.INTERFACE_AND_TYPOGRAPHY -> current.copy(
                device = current.device.copy(
                    uiScale = defaultDevice.uiScale,
                    mobileHudLayout = defaultDevice.mobileHudLayout,
                ),
                account = current.account.copy(
                    fontFamily = defaultAccount.fontFamily,
                    uiFontScale = defaultAccount.uiFontScale,
                    dialogueFontScale = defaultAccount.dialogueFontScale,
                    chatFontScale = defaultAccount.chatFontScale,
                    theme = defaultAccount.theme,
                    windowFrameType = defaultAccount.windowFrameType,
                    hudVisibility = defaultAccount.hudVisibility,
                ),
            )
            SettingCategory.DISPLAY_AND_PERFORMANCE -> current.copy(
                device = current.device.copy(
                    windowMode = defaultDevice.windowMode,
                    resolutionWidth = defaultDevice.resolutionWidth,
                    resolutionHeight = defaultDevice.resolutionHeight,
                    vSync = defaultDevice.vSync,
                    fpsLimit = defaultDevice.fpsLimit,
                    worldIntegerZoom = defaultDevice.worldIntegerZoom,
                    mobileBatteryProfile = defaultDevice.mobileBatteryProfile,
                    keepScreenOn = defaultDevice.keepScreenOn,
                    maxVisiblePlayers = defaultDevice.maxVisiblePlayers,
                    showOtherFollowers = defaultDevice.showOtherFollowers,
                    nameplates = defaultDevice.nameplates,
                ),
            )
            SettingCategory.AUDIO -> current.copy(
                device = current.device.copy(audio = defaultDevice.audio),
            )
            SettingCategory.CONTROLS_AND_INPUT -> current.copy(
                device = current.device.copy(
                    promptGlyphStyle = defaultDevice.promptGlyphStyle,
                    mobileHudLayout = defaultDevice.mobileHudLayout,
                    hapticsEnabled = defaultDevice.hapticsEnabled,
                ),
                account = current.account.copy(
                    inputPreset = defaultAccount.inputPreset,
                    actionMap = defaultAccount.actionMap,
                    runInputMode = defaultAccount.runInputMode,
                    menuRepeatSpeed = defaultAccount.menuRepeatSpeed,
                ),
            )
            SettingCategory.GAMEPLAY_AND_BATTLE -> current.copy(
                account = current.account.copy(
                    textSpeed = defaultAccount.textSpeed,
                    battleAnimationsEnabled = defaultAccount.battleAnimationsEnabled,
                    battleStyle = defaultAccount.battleStyle,
                    rememberLastBattleCursor = defaultAccount.rememberLastBattleCursor,
                    showDetailedHpNumbers = defaultAccount.showDetailedHpNumbers,
                    safetyConfirmations = defaultAccount.safetyConfirmations,
                ),
            )
            SettingCategory.SOCIAL_CHAT_PRIVACY -> current.copy(
                account = current.account.copy(
                    chat = defaultAccount.chat,
                    privacy = defaultAccount.privacy,
                ),
            )
            SettingCategory.ACCESSIBILITY -> current.copy(
                account = current.account.copy(
                    colorblindMode = defaultAccount.colorblindMode,
                    reduceMotion = defaultAccount.reduceMotion,
                    highContrastFocus = defaultAccount.highContrastFocus,
                    singleTapHoldAssist = defaultAccount.singleTapHoldAssist,
                ),
            )
            SettingCategory.LANGUAGE_AND_SYSTEM -> current.copy(
                account = current.account.copy(language = defaultAccount.language),
            )
        }
    }
}
