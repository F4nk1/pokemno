package com.pokemno.client.state

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Preferences
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.feature.battle.BattleInputAction
import com.pokemno.client.feature.battle.BattleUiConfig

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
        state.battleUiConfig.unifiedThemeId = p.getString("battleUnifiedTheme", "classic").ifBlank { "classic" }
        state.battleUiConfig.partyGadgetOverride = p.getString("battlePartyOverride", "")
        state.battleUiConfig.combatLogOverride = p.getString("battleLogOverride", "")
        state.battleUiConfig.bagStyleId = p.getString("battleBagStyle", "hoenn_backpack").ifBlank { "hoenn_backpack" }
        state.battleUiConfig.combatLogOpenByDefault = p.getBoolean("battleLogOpen", true)
        state.battleUiConfig.combatLogOpacity = p.getFloat("battleLogOpacity", 0.90f).coerceIn(0.35f, 1f)
        for (key in listOf(BattleUiConfig.KEY_PLAYER_SPRITE, BattleUiConfig.KEY_OPPONENT_SPRITE)) {
            val t = state.battleUiConfig.transformFor(key)
            t.offsetX = p.getFloat("battle_offX_$key", 0f).coerceIn(-220f, 220f)
            t.offsetY = p.getFloat("battle_offY_$key", 0f).coerceIn(-160f, 160f)
            t.scale = p.getFloat("battle_scale_$key", 1f).coerceIn(0.75f, 1.35f)
        }
        for (act in BattleInputAction.values()) {
            val k = p.getInteger("battle_key_${act.name}", -1)
            if (k >= 0) state.battleKeybinds.setRawPrimary(act, k)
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
        p.putString("battleUnifiedTheme", state.battleUiConfig.unifiedThemeId)
        p.putString("battlePartyOverride", state.battleUiConfig.partyGadgetOverride)
        p.putString("battleLogOverride", state.battleUiConfig.combatLogOverride)
        p.putString("battleBagStyle", state.battleUiConfig.bagStyleId)
        p.putBoolean("battleLogOpen", state.battleUiConfig.combatLogOpenByDefault)
        p.putFloat("battleLogOpacity", state.battleUiConfig.combatLogOpacity)
        for ((key, t) in state.battleUiConfig.elementOffsets) {
            p.putFloat("battle_offX_$key", t.offsetX)
            p.putFloat("battle_offY_$key", t.offsetY)
            p.putFloat("battle_scale_$key", t.scale)
        }
        for (act in BattleInputAction.values()) {
            p.putInteger("battle_key_${act.name}", state.battleKeybinds.primaryKey(act))
        }
        p.flush()
    }
}
