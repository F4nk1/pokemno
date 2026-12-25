package com.pokemno.client.net

import com.pokemno.client.domain.GameEvent
import com.pokemno.client.domain.GameState
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString
import pokemno.v1.Pokemno
import java.net.URLEncoder
import java.util.concurrent.ExecutorService
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger

class WsProtobufClient(
    private val state: GameState,
    private val api: ApiClient? = null,
    private val executor: ExecutorService? = null,
) {
    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(0, TimeUnit.MILLISECONDS)
        .pingInterval(20, TimeUnit.SECONDS)
        .build()

    @Volatile private var ws: WebSocket? = null
    @Volatile private var lastBaseUrl: String = ""
    @Volatile private var lastRoomId: String = ""
    private val manualDisconnect = AtomicBoolean(false)
    private val reconnecting = AtomicBoolean(false)
    private val reconnectAttempts = AtomicInteger(0)

    fun connect(baseUrl: String, accessToken: String, roomId: String) {
        manualDisconnect.set(true)
        val prev = ws
        ws = null
        prev?.close(1000, "reconnect")

        lastBaseUrl = baseUrl
        lastRoomId = roomId
        manualDisconnect.set(false)
        openSocket(baseUrl, accessToken, roomId)
    }

    private fun openSocket(baseUrl: String, accessToken: String, roomId: String) {
        val wsBase = toWsUrl(baseUrl)
        val encodedToken = URLEncoder.encode(accessToken, "UTF-8")
        val encodedRoom = URLEncoder.encode(roomId, "UTF-8")
        val url = "$wsBase/ws?token=$encodedToken&roomId=$encodedRoom"

        val req = Request.Builder().url(url).build()
        ws = client.newWebSocket(req, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                reconnectAttempts.set(0)
                reconnecting.set(false)
                state.wsConnected = true
                state.pendingEvents.add(GameEvent.ConnectionChanged(true, "Conectado"))
            }

            override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
                try {
                    val env = Pokemno.ServerEnvelope.parseFrom(bytes.toByteArray())
                    dispatchEnvelope(env)
                } catch (e: Exception) {
                    state.lastError = "Error protobuf: ${e.message}"
                    state.pendingEvents.add(GameEvent.ErrorReceived(-1, state.lastError!!))
                }
            }

            override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                webSocket.close(code, reason)
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                if (ws !== webSocket) return
                state.wsConnected = false
                val msg = reason.ifBlank { "Conexión cerrada ($code)" }
                state.pendingEvents.add(GameEvent.ConnectionChanged(false, msg))
                if (!manualDisconnect.get() && code != 1000 && code != 4001) {
                    scheduleReconnect()
                }
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                if (ws !== webSocket) return
                state.wsConnected = false
                val msg = t.message ?: "Error de conexión WebSocket"
                state.lastError = msg
                state.pendingEvents.add(GameEvent.ConnectionChanged(false, msg))
                if (!manualDisconnect.get()) {
                    scheduleReconnect()
                }
            }
        })
    }

    private fun scheduleReconnect() {
        val exec = executor ?: return
        val session = state.session ?: return
        if (lastBaseUrl.isBlank() || lastRoomId.isBlank()) return
        val attempt = reconnectAttempts.incrementAndGet()
        if (attempt > 4) return
        if (!reconnecting.compareAndSet(false, true)) return

        exec.submit {
            try {
                Thread.sleep((attempt * 1500L).coerceAtMost(6000L))
                if (manualDisconnect.get()) return@submit
                var activeSession = state.session ?: session
                if (api != null && activeSession.refreshToken.isNotBlank()) {
                    try {
                        activeSession = api.refreshToken(lastBaseUrl, activeSession)
                        state.session = activeSession
                    } catch (_: Exception) {
                    }
                }
                if (!manualDisconnect.get()) {
                    openSocket(lastBaseUrl, activeSession.accessToken, lastRoomId)
                }
            } catch (_: InterruptedException) {
            } finally {
                reconnecting.set(false)
            }
        }
    }

    fun disconnect() {
        manualDisconnect.set(true)
        reconnectAttempts.set(0)
        reconnecting.set(false)
        val current = ws
        ws = null
        current?.close(1000, "logout")
        state.wsConnected = false
    }

    fun sendPing() {
        send(Pokemno.ClientEnvelope.newBuilder().setPing(Pokemno.Ping.getDefaultInstance()).build())
    }

    fun sendMoveStep(direction: Pokemno.Direction, running: Boolean = false) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setMoveStep(
                    Pokemno.MoveStep.newBuilder()
                        .setSeq(state.nextMoveSeq())
                        .setDirection(direction)
                        .setRunning(running)
                        .build(),
                )
                .build(),
        )
    }

    fun sendInteract(direction: Pokemno.Direction = Pokemno.Direction.DIRECTION_DOWN) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setInteract(Pokemno.Interact.newBuilder().setDirection(direction).build())
                .build(),
        )
    }

    fun sendConfirmFerry(npcId: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setConfirmFerry(Pokemno.ConfirmFerry.newBuilder().setNpcId(npcId).build())
                .build(),
        )
    }

    fun sendRequestStarters() {
        send(Pokemno.ClientEnvelope.newBuilder().setRequestStarters(Pokemno.RequestStarters.getDefaultInstance()).build())
    }

    fun sendChooseStarter(slot: Int) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setChooseStarter(Pokemno.ChooseStarter.newBuilder().setSlot(slot).build())
                .build(),
        )
    }

    fun sendUpdateAvatar(style: Pokemno.AvatarStyle) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setUpdateAvatar(Pokemno.UpdateAvatar.newBuilder().setAvatar(style).build())
                .build(),
        )
    }

    fun sendUseOverworldItem(itemId: String, pokemonId: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setUseItem(Pokemno.UseItem.newBuilder().setItemId(itemId).setPokemonId(pokemonId).build())
                .build(),
        )
    }

    fun sendEquipItem(itemId: String, pokemonId: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setEquipItem(Pokemno.EquipItem.newBuilder().setItemId(itemId).setPokemonId(pokemonId).build())
                .build(),
        )
    }

    fun sendReorderParty(fromSlot: Int, toSlot: Int) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setReorderParty(
                    Pokemno.ReorderParty.newBuilder()
                        .setFromSlot(fromSlot)
                        .setToSlot(toSlot)
                        .build(),
                )
                .build(),
        )
    }

    fun sendLearnMoveChoice(pokemonId: String, moveId: String, replaceSlot: Int) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setLearnMoveChoice(
                    Pokemno.LearnMoveChoice.newBuilder()
                        .setPokemonId(pokemonId)
                        .setMoveId(moveId)
                        .setReplaceSlot(replaceSlot)
                        .build(),
                )
                .build(),
        )
    }

    fun sendBuyItem(itemId: String, quantity: Int = 1) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setBuyItem(Pokemno.BuyItem.newBuilder().setItemId(itemId).setQuantity(quantity).build())
                .build(),
        )
    }

    fun sendSellItem(itemId: String, quantity: Int = 1) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setSellItem(Pokemno.SellItem.newBuilder().setItemId(itemId).setQuantity(quantity).build())
                .build(),
        )
    }

    fun sendFlyToMap(mapId: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setFlyToMap(Pokemno.FlyToMap.newBuilder().setMapId(mapId).build())
                .build(),
        )
    }

    fun sendRenamePokemon(pokemonId: String, nickname: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setRenamePokemon(Pokemno.RenamePokemon.newBuilder().setPokemonId(pokemonId).setNickname(nickname).build())
                .build(),
        )
    }

    fun sendReleasePokemon(pokemonId: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setReleasePokemon(Pokemno.ReleasePokemon.newBuilder().setPokemonId(pokemonId).build())
                .build(),
        )
    }

    fun sendFieldAction(action: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setFieldAction(Pokemno.FieldAction.newBuilder().setAction(action).build())
                .build(),
        )
    }

    fun sendRequestPc() = send(Pokemno.ClientEnvelope.newBuilder().setRequestPc(Pokemno.RequestPc.getDefaultInstance()).build())
    fun sendDepositPokemon(pokemonId: String) = send(Pokemno.ClientEnvelope.newBuilder().setDepositPokemon(Pokemno.DepositPokemon.newBuilder().setPokemonId(pokemonId).build()).build())
    fun sendWithdrawPokemon(pokemonId: String) = send(Pokemno.ClientEnvelope.newBuilder().setWithdrawPokemon(Pokemno.WithdrawPokemon.newBuilder().setPokemonId(pokemonId).build()).build())
    fun sendRequestPokedex() = send(Pokemno.ClientEnvelope.newBuilder().setRequestPokedex(Pokemno.RequestPokedex.getDefaultInstance()).build())
    fun sendRequestProfile() = send(Pokemno.ClientEnvelope.newBuilder().setRequestProfile(Pokemno.RequestProfile.getDefaultInstance()).build())
    fun sendChat(text: String) = send(Pokemno.ClientEnvelope.newBuilder().setSendChat(Pokemno.SendChat.newBuilder().setText(text).build()).build())
    fun sendChallengePvp(targetUserId: String) = send(Pokemno.ClientEnvelope.newBuilder().setChallengePvp(Pokemno.ChallengePvp.newBuilder().setTargetUserId(targetUserId).build()).build())
    fun sendRespondPvp(challengeId: String, accept: Boolean) = send(Pokemno.ClientEnvelope.newBuilder().setRespondPvp(Pokemno.RespondPvp.newBuilder().setChallengeId(challengeId).setAccept(accept).build()).build())
    fun sendTradeRequest(targetUserId: String) = send(Pokemno.ClientEnvelope.newBuilder().setTradeRequest(Pokemno.TradeRequest.newBuilder().setTargetUserId(targetUserId).build()).build())
    fun sendTradeRespond(tradeId: String, accept: Boolean) = send(Pokemno.ClientEnvelope.newBuilder().setTradeRespond(Pokemno.TradeRespond.newBuilder().setTradeId(tradeId).setAccept(accept).build()).build())
    fun sendTradeSelectMon(tradeId: String, pokemonId: String) = send(Pokemno.ClientEnvelope.newBuilder().setTradeSelectMon(Pokemno.TradeSelectMon.newBuilder().setTradeId(tradeId).setPokemonId(pokemonId).build()).build())
    fun sendTradeConfirm(tradeId: String) = send(Pokemno.ClientEnvelope.newBuilder().setTradeConfirm(Pokemno.TradeConfirm.newBuilder().setTradeId(tradeId).build()).build())
    fun sendTradeCancel(tradeId: String) = send(Pokemno.ClientEnvelope.newBuilder().setTradeCancel(Pokemno.TradeCancel.newBuilder().setTradeId(tradeId).build()).build())

    fun sendBattleMove(battleId: String, slot: Int, megaEvolve: Boolean) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setBattleAction(
                    Pokemno.BattleAction.newBuilder()
                        .setBattleId(battleId)
                        .setMove(
                            Pokemno.UseMove.newBuilder()
                                .setSlot(slot)
                                .setMegaEvolve(megaEvolve)
                                .build(),
                        )
                        .build(),
                )
                .build(),
        )
    }

    fun sendThrowBall(battleId: String, itemId: String = "ITEM_POKE_BALL") {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setBattleAction(
                    Pokemno.BattleAction.newBuilder()
                        .setBattleId(battleId)
                        .setThrowBall(Pokemno.ThrowBall.newBuilder().setItemId(itemId).build())
                        .build(),
                )
                .build(),
        )
    }

    fun sendBattleItem(
        battleId: String,
        itemId: String = "ITEM_POTION",
        targetPokemonId: String = "",
        moveSlot: Int = -1,
    ) {
        val builder = Pokemno.UseBattleItem.newBuilder().setItemId(itemId)
        if (targetPokemonId.isNotBlank()) builder.setTargetPokemonId(targetPokemonId)
        if (moveSlot >= 0) builder.setMoveSlot(moveSlot)
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setBattleAction(
                    Pokemno.BattleAction.newBuilder()
                        .setBattleId(battleId)
                        .setUseItem(builder.build())
                        .build(),
                )
                .build(),
        )
    }

    fun sendSwitchPokemon(battleId: String, pokemonId: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setBattleAction(
                    Pokemno.BattleAction.newBuilder()
                        .setBattleId(battleId)
                        .setSwitchPokemon(Pokemno.SwitchPokemon.newBuilder().setPokemonId(pokemonId).build())
                        .build(),
                )
                .build(),
        )
    }

    fun sendRun(battleId: String) {
        send(
            Pokemno.ClientEnvelope.newBuilder()
                .setBattleAction(
                    Pokemno.BattleAction.newBuilder()
                        .setBattleId(battleId)
                        .setRun(Pokemno.RunAction.getDefaultInstance())
                        .build(),
                )
                .build(),
        )
    }

    private fun send(env: Pokemno.ClientEnvelope) {
        val current = ws ?: return
        current.send(env.toByteArray().toByteString())
    }

    private fun dispatchEnvelope(env: Pokemno.ServerEnvelope) {
        when (env.payloadCase) {
            Pokemno.ServerEnvelope.PayloadCase.WELCOME -> state.applyWelcome(env.welcome)
            Pokemno.ServerEnvelope.PayloadCase.MOVE_ACK -> state.applyMoveAck(env.moveAck)
            Pokemno.ServerEnvelope.PayloadCase.PLAYER_MOVED -> state.applyPlayerMoved(env.playerMoved)
            Pokemno.ServerEnvelope.PayloadCase.PLAYER_LEFT -> state.applyPlayerLeft(env.playerLeft.userId)
            Pokemno.ServerEnvelope.PayloadCase.AVATAR_UPDATED -> state.applyAvatarUpdated(env.avatarUpdated)
            Pokemno.ServerEnvelope.PayloadCase.INVENTORY_UPDATE -> state.applyInventoryUpdate(env.inventoryUpdate)
            Pokemno.ServerEnvelope.PayloadCase.SHOP_OPENED -> state.pendingEvents.add(GameEvent.ShopOpened(env.shopOpened))
            Pokemno.ServerEnvelope.PayloadCase.PC_STATE -> state.pendingEvents.add(GameEvent.PcUpdated(env.pcState))
            Pokemno.ServerEnvelope.PayloadCase.POKEDEX_STATE -> state.pendingEvents.add(GameEvent.PokedexUpdated(env.pokedexState))
            Pokemno.ServerEnvelope.PayloadCase.TRAINER_PROFILE -> state.pendingEvents.add(GameEvent.ProfileUpdated(env.trainerProfile))
            Pokemno.ServerEnvelope.PayloadCase.CHAT_BROADCAST -> state.applyChat(env.chatBroadcast)
            Pokemno.ServerEnvelope.PayloadCase.FEED_BROADCAST -> state.applyFeed(env.feedBroadcast)
            Pokemno.ServerEnvelope.PayloadCase.PVP_CHALLENGE -> state.pendingEvents.add(GameEvent.PvpChallengeReceived(env.pvpChallenge))
            Pokemno.ServerEnvelope.PayloadCase.MOVE_LEARN_PROMPT -> state.pendingEvents.add(GameEvent.MoveLearnPrompted(env.moveLearnPrompt))
            Pokemno.ServerEnvelope.PayloadCase.TRADE_INVITE -> state.pendingEvents.add(GameEvent.TradeInviteReceived(env.tradeInvite))
            Pokemno.ServerEnvelope.PayloadCase.TRADE_STATE -> state.pendingEvents.add(GameEvent.TradeStateUpdated(env.tradeState))
            Pokemno.ServerEnvelope.PayloadCase.FERRY_PROMPT -> state.pendingEvents.add(GameEvent.FerryPromptReceived(env.ferryPrompt))
            Pokemno.ServerEnvelope.PayloadCase.STARTER_OPTIONS -> state.applyStarterOptions(env.starterOptions)
            Pokemno.ServerEnvelope.PayloadCase.STARTER_CHOSEN -> state.applyStarterChosen(env.starterChosen)
            Pokemno.ServerEnvelope.PayloadCase.BATTLE_STATE -> state.applyBattleState(env.battleState)
            Pokemno.ServerEnvelope.PayloadCase.DIALOG -> state.applyDialog(env.dialog)
            Pokemno.ServerEnvelope.PayloadCase.ERROR -> {
                state.lastError = env.error.message
                state.pendingEvents.add(GameEvent.ErrorReceived(env.error.code, env.error.message))
            }
            else -> Unit
        }
    }

    companion object {
        fun toWsUrl(httpUrl: String): String {
            val clean = ApiClient.normalize(httpUrl)
            return when {
                clean.startsWith("https://") -> "wss://" + clean.removePrefix("https://")
                clean.startsWith("http://") -> "ws://" + clean.removePrefix("http://")
                clean.startsWith("wss://") || clean.startsWith("ws://") -> clean
                else -> "ws://$clean"
            }
        }
    }
}
