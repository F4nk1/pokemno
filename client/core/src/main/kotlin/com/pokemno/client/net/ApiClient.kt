package com.pokemno.client.net

import com.pokemno.client.domain.RoomInfo
import com.pokemno.client.domain.UserSession
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.IOException
import java.util.concurrent.TimeUnit

class ApiException(val statusCode: Int, override val message: String) : IOException(message)

data class RoomRulesInput(
    val maxGeneration: Int = 9,
    val megaEnabled: Boolean = true,
    val permadeath: Boolean = false,
    val levelCapByBadge: Boolean = true,
    val firstEncounterOnly: Boolean = true,
    val dupesClause: Boolean = true,
    val shinyClause: Boolean = true,
    val uniqueStarters: Boolean = true,
    val randomizeStarters: Boolean = true,
    val randomizeWild: Boolean = true,
    val randomizeTrainers: Boolean = true,
    val randomizeItems: Boolean = true,
) {
    fun toJson(): JSONObject = JSONObject()
        .put("maxGeneration", maxGeneration)
        .put("megaEnabled", megaEnabled)
        .put("permadeath", permadeath)
        .put("levelCapByBadge", levelCapByBadge)
        .put("firstEncounterOnly", firstEncounterOnly)
        .put("dupesClause", dupesClause)
        .put("shinyClause", shinyClause)
        .put("uniqueStarters", uniqueStarters)
        .put("randomizeStarters", randomizeStarters)
        .put("randomizeWild", randomizeWild)
        .put("randomizeTrainers", randomizeTrainers)
        .put("randomizeItems", randomizeItems)
        .put("scaleByZoneBst", true)
}

class ApiClient {
    private val jsonMedia = "application/json; charset=utf-8".toMediaType()
    private val client = OkHttpClient.Builder()
        .connectTimeout(8, TimeUnit.SECONDS)
        .readTimeout(12, TimeUnit.SECONDS)
        .writeTimeout(12, TimeUnit.SECONDS)
        .build()

    fun register(baseUrl: String, username: String, password: String): UserSession =
        authenticate(baseUrl, "/api/v1/register", username, password)

    fun login(baseUrl: String, username: String, password: String): UserSession =
        authenticate(baseUrl, "/api/v1/login", username, password)

    fun refreshToken(baseUrl: String, current: UserSession): UserSession {
        val body = JSONObject()
            .put("refresh_token", current.refreshToken)
            .toString()
            .toRequestBody(jsonMedia)
        val req = Request.Builder()
            .url(normalize(baseUrl) + "/api/v1/refresh")
            .post(body)
            .build()
        val json = executeJson(req)
        val token = json.optJSONObject("token") ?: json
        return current.copy(
            accessToken = token.getString("access_token"),
            refreshToken = token.optString("refresh_token", current.refreshToken),
        )
    }

    fun logout(baseUrl: String, refreshToken: String) {
        if (refreshToken.isBlank()) return
        try {
            val body = JSONObject()
                .put("refresh_token", refreshToken)
                .toString()
                .toRequestBody(jsonMedia)
            val req = Request.Builder()
                .url(normalize(baseUrl) + "/api/v1/logout")
                .post(body)
                .build()
            client.newCall(req).execute().close()
        } catch (_: Exception) {
        }
    }

    private fun authenticate(baseUrl: String, path: String, username: String, password: String): UserSession {
        val body = JSONObject()
            .put("username", username.trim())
            .put("password", password)
            .toString()
            .toRequestBody(jsonMedia)
        val req = Request.Builder()
            .url(normalize(baseUrl) + path)
            .post(body)
            .build()
        val json = executeJson(req)
        val user = json.getJSONObject("user")
        val token = json.getJSONObject("token")
        return UserSession(
            userId = user.getString("id"),
            username = user.getString("username"),
            accessToken = token.getString("access_token"),
            refreshToken = token.getString("refresh_token"),
        )
    }

    fun listRooms(baseUrl: String, accessToken: String): List<RoomInfo> {
        val req = Request.Builder()
            .url(normalize(baseUrl) + "/api/v1/rooms")
            .header("Authorization", "Bearer $accessToken")
            .get()
            .build()
        val json = executeJson(req)
        val arr = json.optJSONArray("rooms") ?: return emptyList()
        val out = ArrayList<RoomInfo>(arr.length())
        for (i in 0 until arr.length()) {
            out.add(parseRoom(arr.getJSONObject(i)))
        }
        return out
    }

    fun createRoom(
        baseUrl: String,
        accessToken: String,
        name: String,
        seed: String,
        maxPlayers: Int = 10,
        rules: RoomRulesInput = RoomRulesInput(),
    ): RoomInfo {
        val payload = JSONObject()
            .put("name", name.trim())
            .put("seed", seed.trim())
            .put("maxPlayers", maxPlayers)
            .put("rules", rules.toJson())
        val req = Request.Builder()
            .url(normalize(baseUrl) + "/api/v1/rooms")
            .header("Authorization", "Bearer $accessToken")
            .post(payload.toString().toRequestBody(jsonMedia))
            .build()
        return parseRoom(executeJson(req))
    }

    fun joinRoom(baseUrl: String, accessToken: String, roomId: String): RoomInfo {
        val req = Request.Builder()
            .url(normalize(baseUrl) + "/api/v1/rooms/$roomId/join")
            .header("Authorization", "Bearer $accessToken")
            .post("{}".toRequestBody(jsonMedia))
            .build()
        val json = executeJson(req)
        return parseRoom(json.getJSONObject("room"))
    }

    fun joinRoomByCode(baseUrl: String, accessToken: String, code: String): RoomInfo {
        val clean = code.trim().uppercase()
        val req = Request.Builder()
            .url(normalize(baseUrl) + "/api/v1/rooms/code/$clean/join")
            .header("Authorization", "Bearer $accessToken")
            .post("{}".toRequestBody(jsonMedia))
            .build()
        val json = executeJson(req)
        return parseRoom(json.getJSONObject("room"))
    }

    fun checkHealth(baseUrl: String): Boolean {
        return try {
            val req = Request.Builder().url(normalize(baseUrl) + "/health").get().build()
            client.newCall(req).execute().use { it.isSuccessful }
        } catch (_: Exception) {
            false
        }
    }

    private fun parseRoom(obj: JSONObject): RoomInfo {
        val rules = obj.optJSONObject("rules")
        return RoomInfo(
            id = obj.getString("id"),
            code = obj.optString("code", ""),
            name = obj.getString("name"),
            seed = obj.optString("seed", ""),
            maxPlayers = obj.optInt("maxPlayers", 10),
            status = obj.optString("status", "open"),
            maxGeneration = rules?.optInt("maxGeneration", 9) ?: 9,
            megaEnabled = rules?.optBoolean("megaEnabled", true) ?: true,
            firstEncounterOnly = rules?.optBoolean("firstEncounterOnly", true) ?: true,
            dupesClause = rules?.optBoolean("dupesClause", true) ?: true,
            shinyClause = rules?.optBoolean("shinyClause", true) ?: true,
            uniqueStarters = rules?.optBoolean("uniqueStarters", true) ?: true,
            permadeath = rules?.optBoolean("permadeath", false) ?: false,
            levelCapByBadge = rules?.optBoolean("levelCapByBadge", true) ?: true,
            randomizeStarters = rules?.optBoolean("randomizeStarters", true) ?: true,
            randomizeWild = rules?.optBoolean("randomizeWild", true) ?: true,
            randomizeTrainers = rules?.optBoolean("randomizeTrainers", true) ?: true,
            randomizeItems = rules?.optBoolean("randomizeItems", true) ?: true,
        )
    }

    private fun executeJson(req: Request): JSONObject {
        client.newCall(req).execute().use { resp ->
            val raw = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) {
                val msg = try {
                    JSONObject(raw).optString("message", "Error HTTP ${resp.code}")
                } catch (_: Exception) {
                    if (raw.isNotBlank()) raw else "Error HTTP ${resp.code}"
                }
                throw ApiException(resp.code, msg)
            }
            return if (raw.isBlank()) JSONObject() else JSONObject(raw)
        }
    }

    companion object {
        fun normalize(url: String): String = url.trim().trimEnd('/')
    }
}
