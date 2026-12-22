package com.pokemno.client.feature.auth

import com.badlogic.gdx.Gdx
import com.pokemno.client.app.AutoLaunchConfig
import com.pokemno.client.domain.GameState
import com.pokemno.client.domain.RoomInfo
import com.pokemno.client.domain.UserSession
import com.pokemno.client.net.ApiClient
import com.pokemno.client.net.RoomRulesInput
import com.pokemno.client.net.WsProtobufClient
import java.util.concurrent.ExecutorService
import kotlin.random.Random

/** Handles asynchronous REST authentication, room listing/creation, and auto-launch flows. */
internal class AuthRoomController(
    private val defaultServerUrl: String,
    private val state: GameState,
    private val api: ApiClient,
    private val ws: WsProtobufClient,
    private val ioExecutor: ExecutorService,
    private val onStatus: (String, Boolean) -> Unit,
    private val onSession: (UserSession) -> Unit,
    private val onRoomsLoaded: (List<RoomInfo>) -> Unit,
    private val onConnectDone: () -> Unit,
) {
    var connectingRoom = false

    fun startAutoLaunch(cfg: AutoLaunchConfig) {
        val url = defaultServerUrl
        connectingRoom = true
        onStatus("Auto-conectando como ${cfg.username}...", false)
        ioExecutor.submit {
            try {
                val session = try {
                    api.login(url, cfg.username, cfg.password)
                } catch (_: Exception) {
                    api.register(url, cfg.username, cfg.password)
                }
                val list = api.listRooms(url, session.accessToken)
                val target = list.firstOrNull { it.name.equals(cfg.roomName, ignoreCase = true) }
                    ?: api.createRoom(url, session.accessToken, cfg.roomName, cfg.seed)
                val joined = api.joinRoom(url, session.accessToken, target.id)
                Gdx.app.postRunnable {
                    state.session = session
                    onSession(session)
                    state.resetRoomState()
                    state.currentRoom = joined
                    ws.connect(url, session.accessToken, joined.id)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable {
                    connectingRoom = false
                    onConnectDone()
                    onStatus("Error en auto-inicio: ${e.message}", true)
                }
            }
        }
    }

    fun checkHealth(url: String) {
        state.serverUrl = url
        onStatus("Comprobando servidor...", false)
        ioExecutor.submit {
            val ok = api.checkHealth(url)
            Gdx.app.postRunnable {
                if (ok) onStatus("Servidor y base de datos PokeData en línea.", false)
                else onStatus("Sin respuesta en $url/health.", true)
            }
        }
    }

    fun submitAuth(url: String, username: String, password: String, isRegister: Boolean) {
        state.serverUrl = url
        if (username.length < 3) return onStatus("El usuario debe tener entre 3 y 24 caracteres.", true)
        if (password.length < 6) return onStatus("La contraseña debe tener al menos 6 caracteres.", true)

        onStatus(if (isRegister) "Registrando entrenador..." else "Iniciando sesión...", false)
        ioExecutor.submit {
            try {
                val session = if (isRegister) api.register(url, username, password) else api.login(url, username, password)
                val list = api.listRooms(url, session.accessToken)
                Gdx.app.postRunnable {
                    state.session = session
                    onSession(session)
                    onRoomsLoaded(list)
                    onStatus("Bienvenido, ${session.username}.", false)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable { onStatus("Error: ${e.message}", true) }
            }
        }
    }

    fun refreshRooms(url: String) {
        val session = state.session ?: return onStatus("Inicia sesión para consultar las salas.", true)
        state.serverUrl = url
        ioExecutor.submit {
            try {
                val list = api.listRooms(url, session.accessToken)
                Gdx.app.postRunnable {
                    onRoomsLoaded(list)
                    onStatus("${list.size} sala(s) disponible(s).", false)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable { onStatus("Error al listar salas: ${e.message}", true) }
            }
        }
    }

    fun createRoom(url: String, rawName: String, rawSeed: String, rules: RoomRulesInput) {
        val session = state.session ?: return onStatus("Inicia sesión antes de crear una sala.", true)
        if (rawName.length < 2) return onStatus("Nombre de sala demasiado corto.", true)
        val seed = rawSeed.ifBlank { "HOENN-${Random.nextInt(10000, 99999)}" }
        state.serverUrl = url
        onStatus("Creando sala...", false)
        ioExecutor.submit {
            try {
                val created = api.createRoom(url, session.accessToken, rawName, seed, rules = rules)
                val list = api.listRooms(url, session.accessToken)
                Gdx.app.postRunnable {
                    onRoomsLoaded(list)
                    onStatus("Sala '${created.name}' creada (código ${created.code}).", false)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable { onStatus("Error al crear sala: ${e.message}", true) }
            }
        }
    }

    fun joinRoomByCode(url: String, code: String) {
        val session = state.session ?: return onStatus("Inicia sesión antes de unirte por código.", true)
        if (code.length < 3) return onStatus("Introduce un código de sala válido.", true)
        if (connectingRoom) return
        connectingRoom = true
        state.serverUrl = url
        onStatus("Buscando sala $code...", false)
        ioExecutor.submit {
            try {
                val joined = api.joinRoomByCode(url, session.accessToken, code)
                Gdx.app.postRunnable {
                    state.resetRoomState()
                    state.currentRoom = joined
                    ws.connect(url, session.accessToken, joined.id)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable {
                    connectingRoom = false
                    onConnectDone()
                    onStatus("Error al unir por código: ${e.message}", true)
                }
            }
        }
    }

    fun joinRoom(url: String, room: RoomInfo) {
        val session = state.session ?: return
        if (connectingRoom) return
        connectingRoom = true
        state.serverUrl = url
        onStatus("Entrando en ${room.name}...", false)
        ioExecutor.submit {
            try {
                val joined = api.joinRoom(url, session.accessToken, room.id)
                Gdx.app.postRunnable {
                    state.resetRoomState()
                    state.currentRoom = joined
                    ws.connect(url, session.accessToken, joined.id)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable {
                    connectingRoom = false
                    onConnectDone()
                    onStatus("Error al entrar: ${e.message}", true)
                }
            }
        }
    }
}
