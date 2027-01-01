package com.pokemno.client.settings

import com.pokemno.client.constants.OptionsTextSpeed
import com.pokemno.client.platform.PlatformKind
import com.pokemno.client.platform.WindowMode
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.nio.charset.StandardCharsets
import java.nio.file.Files

class SettingsEngineTest {

    @Test
    fun registryCoversAll8CategoriesAndFiltersDesktopVsMobile() {
        for (category in SettingCategory.entries) {
            val allInCat = SettingsRegistry.allDescriptors.filter { it.category == category }
            assertTrue("Category $category must declare at least one descriptor", allInCat.isNotEmpty())
        }

        val desktopDisplay = SettingsRegistry.forCategory(SettingCategory.DISPLAY_AND_PERFORMANCE, PlatformKind.DESKTOP)
        assertTrue(desktopDisplay.any { it.id == "display.windowMode" })
        assertFalse(desktopDisplay.any { it.id == "display.mobileBatteryProfile" })

        val mobileControls = SettingsRegistry.forCategory(SettingCategory.CONTROLS_AND_INPUT, PlatformKind.ANDROID)
        assertTrue(mobileControls.any { it.id == "controls.mobileDpadMode" })
        assertFalse(mobileControls.any { it.id == "controls.preset" })

        val searchResults = SettingsRegistry.search("tipografía", PlatformKind.DESKTOP)
        assertTrue(searchResults.any { it.id == "ui.fontFamily" })
    }

    @Test
    fun liveUpdatesDebounceSavesEffectiveVolumeAndAutoRevertDisplayAfter10s() {
        val memStorage = InMemorySettingsStorage()
        val store = SettingsStore(
            storage = memStorage,
            saveDebounceSeconds = 0.40f,
            displayConfirmTimeoutSeconds = 10.0f,
        )

        // Live typography & theme update
        store.updateAccount {
            it.copy(
                fontFamily = FontFamilyPreset.HIGH_LEGIBILITY,
                theme = ThemePreset.EMERALD_CLASSIC,
                windowFrameType = 19,
            )
        }
        assertEquals(FontFamilyPreset.HIGH_LEGIBILITY, store.state.value.account.fontFamily)
        assertEquals(19, store.state.value.account.windowFrameType)
        // Not saved yet due to debounce
        assertEquals(0, memStorage.accountSaveCount)

        // Debounce fires after 0.45s
        store.tick(0.45f)
        assertEquals(1, memStorage.accountSaveCount)

        // Effective volume respects muteWhenUnfocused
        store.updateDevice(immediateSave = true) {
            it.copy(audio = it.audio.copy(masterVolume = 0.8f, bgmVolume = 0.5f, muteWhenUnfocused = true))
        }
        assertEquals(0.4f, store.effectiveVolume(AudioChannel.BGM, windowFocused = true), 0.0001f)
        assertEquals(0.0f, store.effectiveVolume(AudioChannel.BGM, windowFocused = false), 0.0001f)

        // Risky PC display mode change auto-reverts after 10 seconds if unconfirmed
        val originalMode = store.current.device.windowMode
        store.beginPendingDisplayChange { it.copy(windowMode = WindowMode.FULLSCREEN, resolutionWidth = 1920, resolutionHeight = 1080) }
        assertNotNull(store.pendingDisplayConfirmation.value)
        assertEquals(WindowMode.FULLSCREEN, store.current.device.windowMode)

        store.tick(5.0f)
        assertNotNull(store.pendingDisplayConfirmation.value)
        store.tick(5.1f)
        assertNull(store.pendingDisplayConfirmation.value)
        assertEquals(originalMode, store.current.device.windowMode)

        // When confirmed in time, persists immediately
        store.beginPendingDisplayChange { it.copy(windowMode = WindowMode.BORDERLESS) }
        store.confirmPendingDisplayChange()
        assertNull(store.pendingDisplayConfirmation.value)
        assertEquals(WindowMode.BORDERLESS, store.current.device.windowMode)
        assertEquals(WindowMode.BORDERLESS, memStorage.storedDevice.windowMode)
    }

    @Test
    fun atomicFilePersistenceMigrationCorruptionRecoveryAndSanitization() {
        val tempDir = Files.createTempDirectory("pokemno-settings-test")
        try {
            // 1. Write legacy v1 device settings -> migrates cleanly to v2
            Files.writeString(
                tempDir.resolve(FileSettingsStorage.DEVICE_FILE_NAME),
                """{"schemaVersion": 1, "soundVolume": 0.6, "uiScale": 9.9, "resolutionWidth": 100}""",
                StandardCharsets.UTF_8,
            )
            // 2. Write corrupted account JSON -> recovers defaults without crashing
            Files.writeString(
                tempDir.resolve(FileSettingsStorage.ACCOUNT_FILE_NAME),
                """{BROKEN JSON""",
                StandardCharsets.UTF_8,
            )

            val storage = FileSettingsStorage(tempDir)
            val store = SettingsStore(storage, saveDebounceSeconds = 0f)

            assertFalse(store.loadResult.recoveredDeviceCorruption)
            assertTrue(store.loadResult.recoveredAccountCorruption)
            assertEquals(CURRENT_DEVICE_SETTINGS_VERSION, store.current.device.schemaVersion)
            assertEquals(0.6f, store.current.device.audio.bgmVolume, 0.0001f)
            assertEquals(1.60f, store.current.device.uiScale, 0.0001f) // clamped from 9.9
            assertEquals(640, store.current.device.resolutionWidth) // clamped from 100

            // 3. Save clean updates atomically (no leftover .tmp files) and reload
            store.updateAccount(immediateSave = true) {
                it.copy(
                    fontFamily = FontFamilyPreset.PIXEL_CLASSIC,
                    textSpeed = OptionsTextSpeed.INSTANT,
                    colorblindMode = ColorblindMode.DEUTERANOPIA,
                    windowFrameType = 999, // must clamp to 19
                )
            }
            assertEquals(19, store.current.account.windowFrameType)
            assertFalse(Files.exists(tempDir.resolve("${FileSettingsStorage.ACCOUNT_FILE_NAME}.tmp")))

            val reloaded = FileSettingsStorage(tempDir).load()
            assertFalse(reloaded.recoveredAccountCorruption)
            assertEquals(FontFamilyPreset.PIXEL_CLASSIC, reloaded.settings.account.fontFamily)
            assertEquals(OptionsTextSpeed.INSTANT, reloaded.settings.account.textSpeed)
            assertEquals(ColorblindMode.DEUTERANOPIA, reloaded.settings.account.colorblindMode)
            assertEquals(19, reloaded.settings.account.windowFrameType)

            // 4. Reset single category preserves unrelated categories
            store.resetCategory(SettingCategory.ACCESSIBILITY)
            assertEquals(ColorblindMode.NONE, store.current.account.colorblindMode)
            assertEquals(FontFamilyPreset.PIXEL_CLASSIC, store.current.account.fontFamily)

            // 5. Export / import round-trip
            val exported = store.exportProfileJson()
            store.resetAllToDefaults()
            assertEquals(FontFamilyPreset.CLEAN_SANS, store.current.account.fontFamily)
            assertTrue(store.importProfileJson(exported))
            assertEquals(FontFamilyPreset.PIXEL_CLASSIC, store.current.account.fontFamily)
        } finally {
            tempDir.toFile().deleteRecursively()
        }
    }
}
