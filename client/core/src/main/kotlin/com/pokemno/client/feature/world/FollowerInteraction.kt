package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import org.json.JSONObject
import pokemno.v1.Pokemno
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.sin

internal data class FollowerReactionResult(
    val text: String,
    val emotion: String,
    val reaction: String,
)

/** Transient physical overworld reaction played by the follower Pokémon when spoken to. */
internal class FollowerReactionAnim(
    val kind: String,
    val baseFacing: Pokemno.Direction,
    val duration: Float = 0.90f,
) {
    var timer: Float = 0f

    fun isFinished(): Boolean = timer >= duration

    fun currentFacing(): Pokemno.Direction {
        val p = (timer / duration.coerceAtLeast(0.1f)).coerceIn(0f, 1f)
        return when (kind) {
            "dance" -> when ((p * 5f).toInt()) {
                0 -> Pokemno.Direction.DIRECTION_DOWN
                1 -> Pokemno.Direction.DIRECTION_LEFT
                2 -> Pokemno.Direction.DIRECTION_UP
                3 -> Pokemno.Direction.DIRECTION_RIGHT
                else -> baseFacing
            }
            "look_around", "nostalgia" -> when ((p * 4f).toInt()) {
                0 -> rotateLeft(baseFacing)
                1 -> rotateRight(baseFacing)
                2 -> rotateLeft(baseFacing)
                else -> baseFacing
            }
            "look_away" -> if (p < 0.7f) opposite(baseFacing) else baseFacing
            "face_up" -> if (p < 0.75f) Pokemno.Direction.DIRECTION_UP else baseFacing
            else -> baseFacing
        }
    }

    fun offsetPx(): Pair<Float, Float> {
        val p = (timer / duration.coerceAtLeast(0.1f)).coerceIn(0f, 1f)
        return when (kind) {
            "hop" -> 0f to (abs(sin(p * PI.toFloat() * 2f)) * 16f)
            "fast_hop" -> 0f to (abs(sin(p * PI.toFloat() * 3f)) * 18f)
            "dance" -> 0f to (abs(sin(p * PI.toFloat() * 2f)) * 12f)
            "shiver", "dizzy" -> (sin(p * PI.toFloat() * 14f) * 4.5f) to 0f
            "cuddle", "poke", "get_closer" -> {
                val nudge = sin(p * PI.toFloat() * 2f) * 8f
                when (baseFacing) {
                    Pokemno.Direction.DIRECTION_LEFT -> -nudge to 0f
                    Pokemno.Direction.DIRECTION_RIGHT -> nudge to 0f
                    Pokemno.Direction.DIRECTION_UP -> 0f to nudge
                    else -> 0f to -nudge
                }
            }
            else -> 0f to (abs(sin(p * PI.toFloat())) * 7f)
        }
    }

    private fun rotateLeft(d: Pokemno.Direction): Pokemno.Direction = when (d) {
        Pokemno.Direction.DIRECTION_DOWN -> Pokemno.Direction.DIRECTION_RIGHT
        Pokemno.Direction.DIRECTION_RIGHT -> Pokemno.Direction.DIRECTION_UP
        Pokemno.Direction.DIRECTION_UP -> Pokemno.Direction.DIRECTION_LEFT
        else -> Pokemno.Direction.DIRECTION_DOWN
    }

    private fun rotateRight(d: Pokemno.Direction): Pokemno.Direction = when (d) {
        Pokemno.Direction.DIRECTION_DOWN -> Pokemno.Direction.DIRECTION_LEFT
        Pokemno.Direction.DIRECTION_LEFT -> Pokemno.Direction.DIRECTION_UP
        Pokemno.Direction.DIRECTION_UP -> Pokemno.Direction.DIRECTION_RIGHT
        else -> Pokemno.Direction.DIRECTION_DOWN
    }

    private fun opposite(d: Pokemno.Direction): Pokemno.Direction = when (d) {
        Pokemno.Direction.DIRECTION_UP -> Pokemno.Direction.DIRECTION_DOWN
        Pokemno.Direction.DIRECTION_DOWN -> Pokemno.Direction.DIRECTION_UP
        Pokemno.Direction.DIRECTION_LEFT -> Pokemno.Direction.DIRECTION_RIGHT
        else -> Pokemno.Direction.DIRECTION_LEFT
    }
}

/**
 * Evaluates authentic PBH follower emotions, contextual messages, and physical reactions
 * compiled from vendor/Pokeemerald-Base-Hispana/src/follower_helper.c & follower_messages.h.
 */
internal object FollowerInteraction {
    private data class PoolEntry(val text: String, val reaction: String)
    private data class NearMbRule(val mb: Int, val radius: Int)
    private data class ConditionalRule(
        val id: String,
        val emotion: String,
        val reaction: String,
        val orFlag: Boolean,
        val texts: List<String>,
        val maps: Set<String>,
        val musics: Set<String>,
        val weathers: Set<String>,
        val types: Set<String>,
        val notTypes: Set<String>,
        val statuses: Set<String>,
        val timeOfDay: Set<String>,
        val onMb: Set<Int>,
        val nearMb: List<NearMbRule>,
    )

    private var loaded = false
    private val pools = HashMap<String, List<PoolEntry>>()
    private val conditionals = ArrayList<ConditionalRule>()

    private fun ensureLoaded() {
        if (loaded) return
        loaded = true
        val file = try {
            Gdx.files?.internal("pack/follower_messages_es.json")
        } catch (_: Exception) {
            null
        } ?: return
        if (!file.exists()) return
        try {
            val root = JSONObject(file.readString("UTF-8"))
            root.optJSONObject("pools")?.let { pObj ->
                pObj.keys().forEach { emo ->
                    val arr = pObj.getJSONArray(emo)
                    val list = ArrayList<PoolEntry>(arr.length())
                    for (i in 0 until arr.length()) {
                        val item = arr.getJSONObject(i)
                        list.add(PoolEntry(item.optString("text", ""), item.optString("reaction", "generic")))
                    }
                    pools[emo] = list
                }
            }
            root.optJSONArray("conditionals")?.let { cArr ->
                for (i in 0 until cArr.length()) {
                    val o = cArr.getJSONObject(i)
                    val cond = o.optJSONObject("conditions") ?: continue
                    val textsArr = o.optJSONArray("texts") ?: continue
                    val texts = List(textsArr.length()) { textsArr.getString(it) }
                    fun strSet(k: String): Set<String> {
                        val a = cond.optJSONArray(k) ?: return emptySet()
                        return (0 until a.length()).map { a.getString(it) }.toSet()
                    }
                    val onMbArr = cond.optJSONArray("onMb")
                    val onMb = if (onMbArr != null) (0 until onMbArr.length()).map { onMbArr.getInt(it) }.toSet() else emptySet()
                    val nearArr = cond.optJSONArray("nearMb")
                    val nearMb = if (nearArr != null) {
                        List(nearArr.length()) { ni ->
                            val n = nearArr.getJSONObject(ni)
                            NearMbRule(n.optInt("mb", 0), n.optInt("radius", 1))
                        }
                    } else emptyList()
                    conditionals.add(
                        ConditionalRule(
                            id = o.optString("id", ""),
                            emotion = o.optString("emotion", "neutral"),
                            reaction = o.optString("reaction", "generic"),
                            orFlag = o.optBoolean("orFlag", false),
                            texts = texts,
                            maps = strSet("maps"),
                            musics = strSet("musics"),
                            weathers = strSet("weathers"),
                            types = strSet("types"),
                            notTypes = strSet("notTypes"),
                            statuses = strSet("statuses"),
                            timeOfDay = strSet("timeOfDay"),
                            onMb = onMb,
                            nearMb = nearMb,
                        ),
                    )
                }
            }
        } catch (_: Exception) {
        }
    }

    private fun normalizeTypeConst(rawType: String): String {
        val up = rawType.uppercase()
        return if (up.startsWith("TYPE_")) up else when (up) {
            "FUEGO", "FIRE" -> "TYPE_FIRE"
            "AGUA", "WATER" -> "TYPE_WATER"
            "PLANTA", "GRASS" -> "TYPE_GRASS"
            "ELÉCTRICO", "ELECTRICO", "ELECTRIC" -> "TYPE_ELECTRIC"
            "HIELO", "ICE" -> "TYPE_ICE"
            "LUCHA", "FIGHTING" -> "TYPE_FIGHTING"
            "VENENO", "POISON" -> "TYPE_POISON"
            "TIERRA", "GROUND" -> "TYPE_GROUND"
            "VOLADOR", "FLYING" -> "TYPE_FLYING"
            "PSÍQUICO", "PSIQUICO", "PSYCHIC" -> "TYPE_PSYCHIC"
            "BICHO", "BUG" -> "TYPE_BUG"
            "ROCA", "ROCK" -> "TYPE_ROCK"
            "FANTASMA", "GHOST" -> "TYPE_GHOST"
            "DRAGÓN", "DRAGON" -> "TYPE_DRAGON"
            "SINIESTRO", "DARK" -> "TYPE_DARK"
            "ACERO", "STEEL" -> "TYPE_STEEL"
            "HADA", "FAIRY" -> "TYPE_FAIRY"
            else -> "TYPE_$up"
        }
    }

    private fun statusToPbh(status: String): String = when (status.uppercase()) {
        "PSN", "TOX", "POISON", "BAD_POISON" -> "STATUS1_POISON"
        "BRN", "BURN" -> "STATUS1_BURN"
        "FRZ", "FREEZE" -> "STATUS1_FREEZE"
        "PAR", "PARALYSIS" -> "STATUS1_PARALYSIS"
        "SLP", "SLEEP" -> "STATUS1_SLEEP"
        else -> ""
    }

    fun evaluate(
        mon: Pokemno.PokemonView,
        mapMeta: MapMeta?,
        followerX: Int,
        followerY: Int,
        dayPhase: String,
        roll: Int,
    ): FollowerReactionResult {
        ensureLoaded()
        val displayName = mon.nickname.ifBlank { mon.name }.ifBlank { "Tu Pokémon" }
        val pbhStatus = statusToPbh(mon.status)
        if (pbhStatus == "STATUS1_POISON") {
            val txt = pools["poisoned"]?.firstOrNull()?.text
                ?: "{NAME} está temblando por los efectos del veneno."
            return FollowerReactionResult(txt.replace("{NAME}", displayName), "poisoned", "shiver")
        }

        val monTypes = mon.typesList.map { normalizeTypeConst(it) }.toSet()
        val mapId = mapMeta?.mapId.orEmpty()
        val music = mapMeta?.music.orEmpty()
        val weather = mapMeta?.weather.orEmpty()
        val onBeh = mapMeta?.behaviorAt(followerX, followerY) ?: 0
        val tod = if (dayPhase == "night") "TIME_NIGHT" else "TIME_DAY"

        val matched = conditionals.filter { rule ->
            val checks = ArrayList<Boolean>()
            if (rule.maps.isNotEmpty()) checks.add(mapId in rule.maps)
            if (rule.musics.isNotEmpty()) checks.add(music in rule.musics)
            if (rule.weathers.isNotEmpty()) checks.add(weather in rule.weathers)
            if (rule.types.isNotEmpty()) checks.add(rule.types.any { it in monTypes })
            if (rule.notTypes.isNotEmpty()) checks.add(rule.notTypes.none { it in monTypes })
            if (rule.statuses.isNotEmpty()) checks.add(pbhStatus in rule.statuses)
            if (rule.timeOfDay.isNotEmpty()) checks.add(tod in rule.timeOfDay)
            if (rule.onMb.isNotEmpty()) checks.add(onBeh in rule.onMb)
            if (rule.nearMb.isNotEmpty()) {
                checks.add(
                    rule.nearMb.any { nr ->
                        mapMeta?.hasNearBehavior(followerX, followerY, nr.mb, nr.radius) == true
                    },
                )
            }
            if (checks.isEmpty()) false else if (rule.orFlag) checks.any { it } else checks.all { it }
        }

        // Prefer specific (non-time-of-day-only) contextual matches first (~65% chance to fire contextual).
        val specific = matched.filter { it.timeOfDay.isEmpty() }
        val contextualPool = if (specific.isNotEmpty()) specific else matched
        if (contextualPool.isNotEmpty() && (roll % 100) < 68) {
            val pick = contextualPool[abs(roll) % contextualPool.size]
            val txt = pick.texts[abs(roll / 7) % pick.texts.size]
            return FollowerReactionResult(txt.replace("{NAME}", displayName), pick.emotion, pick.reaction)
        }

        val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 1f
        val candidates = when {
            hpRatio < 0.30f -> listOf("sad", "upset", "pensive")
            mon.friendship >= 180 -> listOf("love", "happy", "music", "happy", "curious")
            mon.friendship >= 100 -> listOf("happy", "music", "neutral", "curious", "love")
            else -> listOf("neutral", "happy", "curious", "pensive", "surprise", "music")
        }
        val emotion = candidates[abs(roll) % candidates.size]
        val pool = pools[emotion]
        if (!pool.isNullOrEmpty()) {
            val entry = pool[abs(roll / 3) % pool.size]
            return FollowerReactionResult(entry.text.replace("{NAME}", displayName), emotion, entry.reaction)
        }
        return FollowerReactionResult("¡$displayName está feliz de caminar contigo!", "happy", "hop")
    }
}
