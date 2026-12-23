package com.pokemno.client.state

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Preferences
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState

/**
 * Persistent user preferences stored in LibGDX Preferences (`pokemno_prefs`),
 * safely falling back to in-memory defaults during headless unit tests.
 */
object ClientPrefs {
    private const val PREF_NAME = "pokemno_prefs"

    private fun prefs(): Preferences? = try {
        Gdx.app?.getPreferences(PREF_NAME)
    } catch (_: Exception) {
        null
    }

    fun loadInto(state: GameState, audio: com.pokemno.client.audio.AudioManager) {
        val p = prefs() ?: return
        state.hudRestOpacity = p.getFloat("hudRestOpacity", 0.42f).coerceIn(0.20f, 1.0f)
        state.textSpeed = p.getString("textSpeed", "fast").ifBlank { "fast" }
        state.battleAnimSpeed = p.getString("battleAnimSpeed", "classic").ifBlank { "classic" }
        state.toggleRun = p.getBoolean("toggleRun", false)
        state.showNames = p.getBoolean("showNames", true)
        state.showOwnName = p.getBoolean("showOwnName", false)
        state.showOverworldInBattle = p.getBoolean("showOverworldInBattle", true)
        state.showFollower = p.getBoolean("showFollower", true)
        state.followerSlotIndex = p.getInteger("followerSlotIndex", 0).coerceIn(0, 5)
        state.autoDeclinePvp = p.getBoolean("autoDeclinePvp", false)
        state.autoDeclineTrade = p.getBoolean("autoDeclineTrade", false)
        audio.musicVolume = p.getFloat("musicVolume", 0.32f).coerceIn(0f, 1f)
        audio.sfxVolume = p.getFloat("sfxVolume", 0.55f).coerceIn(0f, 1f)
        state.hotbarInitialized = p.getBoolean("hotbar_initialized", false)
        for (i in state.hotbarSlots.indices) {
            state.hotbarSlots[i] = p.getString("hotbar_slot_$i", "").trim()
        }
    }

    fun saveFrom(state: GameState, audio: com.pokemno.client.audio.AudioManager) {
        val p = prefs() ?: return
        p.putFloat("hudRestOpacity", state.hudRestOpacity)
        p.putString("textSpeed", state.textSpeed)
        p.putString("battleAnimSpeed", state.battleAnimSpeed)
        p.putBoolean("toggleRun", state.toggleRun)
        p.putBoolean("showNames", state.showNames)
        p.putBoolean("showOwnName", state.showOwnName)
        p.putBoolean("showOverworldInBattle", state.showOverworldInBattle)
        p.putBoolean("showFollower", state.showFollower)
        p.putInteger("followerSlotIndex", state.followerSlotIndex)
        p.putBoolean("autoDeclinePvp", state.autoDeclinePvp)
        p.putBoolean("autoDeclineTrade", state.autoDeclineTrade)
        p.putFloat("musicVolume", audio.musicVolume)
        p.putFloat("sfxVolume", audio.sfxVolume)
        p.putBoolean("hotbar_initialized", state.hotbarInitialized)
        for (i in state.hotbarSlots.indices) {
            p.putString("hotbar_slot_$i", state.hotbarSlots[i])
        }
        p.flush()
    }
}
