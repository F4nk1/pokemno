package com.pokemno.client.audio

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.audio.Music
import com.badlogic.gdx.audio.Sound
import com.pokemno.client.feature.world.MapPack
import org.json.JSONObject

class AudioManager {
    private var currentTrackKey: String = ""
    private var currentMusic: Music? = null
    private val sfxCache = HashMap<String, Sound>()
    private val cryCache = LinkedHashMap<Int, Sound>(32, 0.75f, true)
    private val missingCries = HashSet<Int>()
    private val manifest = HashMap<String, String>()

    var musicVolume: Float = 0.32f
        set(value) {
            field = value.coerceIn(0f, 1f)
            if (!muted) currentMusic?.volume = field
        }

    var sfxVolume: Float = 0.55f
        set(value) {
            field = value.coerceIn(0f, 1f)
        }

    var muted: Boolean = false
        set(value) {
            field = value
            currentMusic?.volume = if (value) 0f else musicVolume
        }

    init {
        loadManifest()
    }

    private fun loadManifest() {
        val f = Gdx.files.internal("pack/audio/audio_manifest.json")
        if (!f.exists()) return
        try {
            val root = JSONObject(f.readString("UTF-8"))
            root.keys().forEach { musId ->
                manifest[musId] = root.getString(musId)
            }
        } catch (_: Exception) {
        }
    }

    fun playMusicById(musicId: String) {
        if (musicId.isBlank()) return
        val key = manifest[musicId]
            ?: musicId.removePrefix("MUS_").lowercase()
        playMusic(key)
    }

    fun playMusicForMap(mapId: String, maps: MapPack? = null, serverMusicId: String = "") {
        val musId = serverMusicId.ifBlank { maps?.metas?.get(mapId)?.music.orEmpty() }
        if (musId.isNotBlank()) {
            playMusicById(musId)
            return
        }
        playMusic("littleroot")
    }

    fun playMusic(key: String) {
        if (key.isBlank() || currentTrackKey == key) return
        val f = Gdx.files.internal("pack/audio/music/$key.ogg")
        if (!f.exists()) return
        currentMusic?.stop()
        currentMusic?.dispose()
        currentMusic = null
        currentTrackKey = key
        try {
            currentMusic = Gdx.audio.newMusic(f).apply {
                isLooping = true
                volume = if (muted) 0f else musicVolume
                play()
            }
        } catch (_: Exception) {
        }
    }

    fun playSfx(name: String, volumeScale: Float = 1f) {
        if (muted || sfxVolume <= 0.01f) return
        val sound = sfxCache.getOrPut(name) {
            val f = Gdx.files.internal("pack/audio/sfx/$name.wav")
            if (!f.exists()) return
            try {
                Gdx.audio.newSound(f)
            } catch (_: Exception) {
                return
            }
        }
        try {
            sound.play((sfxVolume * volumeScale).coerceIn(0f, 1f))
        } catch (_: Exception) {
        }
    }

    /** Reproduce el grito real de Pokeemerald-Base-Hispana para cualquier especie (#1..#1025) con caché LRU. */
    fun playCry(speciesId: Int) {
        if (muted || sfxVolume <= 0.01f || speciesId <= 0 || missingCries.contains(speciesId)) return
        val snd = cryCache[speciesId] ?: run {
            val f = Gdx.files.internal("pack/audio/cries/$speciesId.ogg")
            if (!f.exists()) {
                missingCries.add(speciesId)
                return
            }
            try {
                val created = Gdx.audio.newSound(f)
                cryCache[speciesId] = created
                while (cryCache.size > 24) {
                    val it = cryCache.entries.iterator()
                    if (!it.hasNext()) break
                    val e = it.next()
                    e.value.dispose()
                    it.remove()
                }
                created
            } catch (_: Exception) {
                missingCries.add(speciesId)
                return
            }
        }
        try {
            snd.play((sfxVolume * 0.85f).coerceIn(0f, 1f))
        } catch (_: Exception) {
        }
    }

    fun dispose() {
        currentMusic?.stop()
        currentMusic?.dispose()
        currentMusic = null
        sfxCache.values.forEach { it.dispose() }
        sfxCache.clear()
        cryCache.values.forEach { it.dispose() }
        cryCache.clear()
    }
}
