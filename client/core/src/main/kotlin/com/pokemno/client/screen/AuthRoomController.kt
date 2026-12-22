package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.pokemno.client.AutoLaunchConfig
import com.pokemno.client.PokemnoGame
import com.pokemno.client.net.RoomRulesInput
import com.pokemno.client.state.RoomInfo
import com.pokemno.client.state.UserSession
import kotlin.random.Random

/** Handles asynchronous REST authentication, room listing/creation, and auto-launch flows. */
internal class AuthRoomController(
    private val game: PokemnoGame,
    private val onStatus: (String, Boolean) -> Unit,
    private val onSession: (UserSession) -> Unit,
    private val onRoomsLoaded: (List<RoomInfo>) -> Unit,
    private val onConnectDone: () -> Unit,
) {
    var connectingRoom = false

    fun startAutoLaunch(cfg: AutoLaunchConfig) {
        val url = game.defaultServerUrl
        connectingRoom = true
        onStatus("Auto-conectando como ${cfg.username}...", false)
        game.ioExecutor.submit {
            try {
                val session = try {
                    game.api.login(url, cfg.username, cfg.password)
                } catch (_: Exception) {
                    game.api.register(url, cfg.username, cfg.password)
                }
                val list = game.api.listRooms(url, session.accessToken)
                val target = list.firstOrNull { it.name.equals(cfg.roomName, ignoreCase = true) }
                    ?: game.api.createRoom(url, session.accessToken, cfg.roomName, cfg.seed)
                val joined = game.api.joinRoom(url, session.accessToken, target.id)
                Gdx.app.postRunnable {
                    game.state.session = session
                    onSession(session)
                    game.state.resetRoomState()
                    game.state.currentRoom = joined
                    game.ws.connect(url, session.accessToken, joined.id)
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
        game.state.serverUrl = url
        onStatus("Comprobando servidor...", false)
        game.ioExecutor.submit {
            val ok = game.api.checkHealth(url)
            Gdx.app.postRunnable {
                if (ok) onStatus("Servidor y base de datos PokeData en línea.", false)
                else onStatus("Sin respuesta en $url/health.", true)
            }
        }
    }

    fun submitAuth(url: String, username: String, password: String, isRegister: Boolean) {
        game.state.serverUrl = url
        if (username.length < 3) return onStatus("El usuario debe tener entre 3 y 24 caracteres.", true)
        if (password.length < 6) return onStatus("La contraseña debe tener al menos 6 caracteres.", true)

        onStatus(if (isRegister) "Registrando entrenador..." else "Iniciando sesión...", false)
        game.ioExecutor.submit {
            try {
                val session = if (isRegister) game.api.register(url, username, password) else game.api.login(url, username, password)
                val list = game.api.listRooms(url, session.accessToken)
                Gdx.app.postRunnable {
                    game.state.session = session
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
        val session = game.state.session ?: return onStatus("Inicia sesión para consultar las salas.", true)
        game.state.serverUrl = url
        game.ioExecutor.submit {
            try {
                val list = game.api.listRooms(url, session.accessToken)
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
        val session = game.state.session ?: return onStatus("Inicia sesión antes de crear una sala.", true)
        if (rawName.length < 2) return onStatus("Nombre de sala demasiado corto.", true)
        val seed = rawSeed.ifBlank { "HOENN-${Random.nextInt(10000, 99999)}" }
        game.state.serverUrl = url
        onStatus("Creando sala...", false)
        game.ioExecutor.submit {
            try {
                val created = game.api.createRoom(url, session.accessToken, rawName, seed, rules = rules)
                val list = game.api.listRooms(url, session.accessToken)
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
        val session = game.state.session ?: return onStatus("Inicia sesión antes de unirte por código.", true)
        if (code.length < 3) return onStatus("Introduce un código de sala válido.", true)
        if (connectingRoom) return
        connectingRoom = true
        game.state.serverUrl = url
        onStatus("Buscando sala $code...", false)
        game.ioExecutor.submit {
            try {
                val joined = game.api.joinRoomByCode(url, session.accessToken, code)
                Gdx.app.postRunnable {
                    game.state.resetRoomState()
                    game.state.currentRoom = joined
                    game.ws.connect(url, session.accessToken, joined.id)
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
        val session = game.state.session ?: return
        if (connectingRoom) return
        connectingRoom = true
        game.state.serverUrl = url
        onStatus("Entrando en ${room.name}...", false)
        game.ioExecutor.submit {
            try {
                val joined = game.api.joinRoom(url, session.accessToken, room.id)
                Gdx.app.postRunnable {
                    game.state.resetRoomState()
                    game.state.currentRoom = joined
                    game.ws.connect(url, session.accessToken, joined.id)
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
