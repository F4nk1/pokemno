package com.pokemno.client.state

import com.pokemno.client.avatar.AvatarPalettePresets
import com.pokemno.client.world.MapPack
import com.pokemno.client.world.StepInterpolator
import pokemno.v1.Pokemno
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.ConcurrentLinkedQueue

data class UserSession(
    val userId: String,
    val username: String,
    val accessToken: String,
    val refreshToken: String,
)

data class RoomInfo(
    val id: String,
    val code: String,
    val name: String,
    val seed: String,
    val maxPlayers: Int,
    val status: String,
    val maxGeneration: Int,
    val megaEnabled: Boolean,
    val firstEncounterOnly: Boolean,
    val dupesClause: Boolean,
    val shinyClause: Boolean,
    val uniqueStarters: Boolean,
    val permadeath: Boolean = false,
    val levelCapByBadge: Boolean = true,
    val randomizeStarters: Boolean = true,
    val randomizeWild: Boolean = true,
    val randomizeTrainers: Boolean = true,
    val randomizeItems: Boolean = true,
)

data class RemotePlayer(
    val id: String,
    val userId: String,
    val username: String,
    var mapId: String,
    var x: Int,
    var y: Int,
    var facing: Pokemno.Direction,
    var renderX: Float,
    var renderY: Float,
    var avatar: Pokemno.AvatarStyle,
    var walkTimer: Float = 0f,
    var running: Boolean = false,
    var leadSpeciesId: Int = 0,
    var leadIsShiny: Boolean = false,
    var surfing: Boolean = false,
    var biking: Boolean = false,
    var inBattle: Boolean = false,
    var followerX: Int = x,
    var followerY: Int = y,
    var followerRenderX: Float = x.toFloat(),
    var followerRenderY: Float = y.toFloat(),
    var followerFacing: Pokemno.Direction = facing,
    var followerAnimTimer: Float = 0f,
    var followerStep: Int = 0,
    var followerVisible: Boolean = false,
    val stepInterp: StepInterpolator = StepInterpolator(x, y),
    val followerInterp: StepInterpolator = StepInterpolator(x, y),
) {
    fun snapFollowerBehind() {
        followerX = x
        followerY = y
        followerRenderX = x.toFloat()
        followerRenderY = y.toFloat()
        followerFacing = facing
        followerVisible = false
        followerInterp.snapTo(x, y)
    }
}

sealed interface GameEvent {
    data object WelcomeReceived : GameEvent
    data class MoveAckReceived(val ack: Pokemno.MoveAck) : GameEvent
    data class StarterChosen(val mon: Pokemno.PokemonView) : GameEvent
    data class StarterOptionsReceived(val choices: List<Pokemno.StarterChoice>) : GameEvent
    data class BattleUpdated(val state: Pokemno.BattleState) : GameEvent
    data class DialogReceived(
        val speaker: String,
        val text: String,
        val fxKind: String = "",
        val fxX: Int = 0,
        val fxY: Int = 0,
        val npcId: String = "",
    ) : GameEvent
    data class AvatarUpdated(val userId: String, val avatar: Pokemno.AvatarStyle) : GameEvent
    data object InventoryUpdated : GameEvent
    data class ShopOpened(val shop: Pokemno.ShopOpened) : GameEvent
    data class PcUpdated(val pc: Pokemno.PcState) : GameEvent
    data class PokedexUpdated(val dex: Pokemno.PokedexState) : GameEvent
    data class ProfileUpdated(val profile: Pokemno.TrainerProfile) : GameEvent
    data class ChatAdded(val msg: Pokemno.ChatBroadcast) : GameEvent
    data class FeedAdded(val feed: Pokemno.FeedBroadcast) : GameEvent
    data class PvpChallengeReceived(val challenge: Pokemno.PvpChallenge) : GameEvent
    data class MoveLearnPrompted(val prompt: Pokemno.MoveLearnPrompt) : GameEvent
    data class TradeInviteReceived(val invite: Pokemno.TradeInvite) : GameEvent
    data class TradeStateUpdated(val trade: Pokemno.TradeState) : GameEvent
    data class FerryPromptReceived(val prompt: Pokemno.FerryPrompt) : GameEvent
    data class ErrorReceived(val code: Int, val message: String) : GameEvent
    data class ConnectionChanged(val connected: Boolean, val detail: String) : GameEvent
}

class GameState(var serverUrl: String) {
    @Volatile var session: UserSession? = null
    @Volatile var currentRoom: RoomInfo? = null
    @Volatile var roomName: String = ""
    @Volatile var roomSeed: String = ""
    @Volatile var onlineCount: Int = 1

    @Volatile var selfChar: Pokemno.CharacterView? = null
    @Volatile var selfAvatar: Pokemno.AvatarStyle = AvatarPalettePresets.defaultStyle()
    @Volatile var mapId: String = "MAP_LITTLEROOT_TOWN"
    @Volatile var mapName: String = "Villa Raíz"
    @Volatile var musicId: String = ""
    @Volatile var mapWidth: Int = 20
    @Volatile var mapHeight: Int = 20
    @Volatile var routeLocked: Boolean = false
    @Volatile var battleEnv: String = "tall_grass"
    @Volatile var surfing: Boolean = false
    @Volatile var biking: Boolean = false
    @Volatile var dayPhase: String = "day"

    @Volatile var starterChoices: List<Pokemno.StarterChoice> = emptyList()
    @Volatile var party: List<Pokemno.PokemonView> = emptyList()
    @Volatile var bag: List<Pokemno.ItemView> = emptyList()
    @Volatile var badges: List<Pokemno.BadgeView> = emptyList()
    @Volatile var money: Int = 3000
    @Volatile var activeBattle: Pokemno.BattleState? = null
    @Volatile var lastDialog: Pokemno.DialogMessage? = null
    @Volatile var wsConnected: Boolean = false
    @Volatile var showFollower: Boolean = true
    @Volatile var followerSlotIndex: Int = 0
    @Volatile var hudRestOpacity: Float = 0.42f
    @Volatile var textSpeed: String = "fast"       // "medium" | "fast" | "instant"
    @Volatile var battleAnimSpeed: String = "classic" // "classic" | "agile"
    @Volatile var toggleRun: Boolean = false
    @Volatile var showNames: Boolean = true
    @Volatile var showOwnName: Boolean = false
    @Volatile var showOverworldInBattle: Boolean = true
    @Volatile var autoDeclinePvp: Boolean = false
    @Volatile var autoDeclineTrade: Boolean = false
    @Volatile var lastError: String? = null
    val hiddenFlags: MutableSet<String> = ConcurrentHashMap.newKeySet()
    val visitedMaps: MutableSet<String> = ConcurrentHashMap.newKeySet()
    val chatLog = java.util.concurrent.CopyOnWriteArrayList<Pokemno.ChatBroadcast>()
    val feedLog = java.util.concurrent.CopyOnWriteArrayList<Pokemno.FeedBroadcast>()

    @Volatile var moveSeq: Int = 0

    val remotePlayers = ConcurrentHashMap<String, RemotePlayer>()
    val pendingEvents = ConcurrentLinkedQueue<GameEvent>()

    fun nextMoveSeq(): Int {
        moveSeq += 1
        return moveSeq
    }

    /** Determina dinámicamente si el mapa tiene hierba salvaje a partir de `maps_meta.json`. */
    fun isWildMap(maps: MapPack? = null, id: String = mapId): Boolean =
        maps?.metas?.get(id)?.hasWild ?: false

    fun itemCount(itemId: String): Int =
        bag.firstOrNull { it.itemId == itemId }?.quantity ?: 0

    fun resetRoomState() {
        currentRoom = null
        roomName = ""
        roomSeed = ""
        onlineCount = 1
        selfChar = null
        selfAvatar = AvatarPalettePresets.defaultStyle()
        mapId = "MAP_LITTLEROOT_TOWN"
        mapName = ""
        musicId = ""
        mapWidth = 20
        mapHeight = 20
        routeLocked = false
        battleEnv = "tall_grass"
        starterChoices = emptyList()
        party = emptyList()
        bag = emptyList()
        badges = emptyList()
        hiddenFlags.clear()
        visitedMaps.clear()
        surfing = false
        biking = false
        dayPhase = "day"
        activeBattle = null
        lastDialog = null
        wsConnected = false
        lastError = null
        remotePlayers.clear()
        pendingEvents.clear()
    }

    private fun replaceRemotePlayers(list: List<Pokemno.CharacterView>) {
        remotePlayers.clear()
        list.forEach { p ->
            if (p.userId != session?.userId) {
                remotePlayers[p.userId] = RemotePlayer(
                    id = p.id,
                    userId = p.userId,
                    username = p.username,
                    mapId = p.mapId,
                    x = p.x,
                    y = p.y,
                    facing = p.facing,
                    renderX = p.x.toFloat(),
                    renderY = p.y.toFloat(),
                    avatar = if (p.hasAvatar() && p.avatar.base.isNotBlank()) p.avatar else AvatarPalettePresets.defaultStyle(),
                    leadSpeciesId = p.leadSpeciesId,
                    leadIsShiny = p.leadIsShiny,
                    surfing = p.surfing,
                    biking = p.biking,
                    inBattle = p.inBattle,
                ).apply { snapFollowerBehind() }
            }
        }
    }

    fun applyWelcome(w: Pokemno.Welcome) {
        roomName = w.roomName
        roomSeed = w.seed
        onlineCount = maxOf(1, w.onlineCount)
        selfChar = w.self
        selfAvatar = if (w.self.hasAvatar() && w.self.avatar.base.isNotBlank()) {
            w.self.avatar
        } else {
            AvatarPalettePresets.defaultStyle()
        }
        mapId = w.self.mapId.ifBlank { "MAP_LITTLEROOT_TOWN" }
        mapName = w.mapName.ifBlank { mapId }
        musicId = w.musicId
        mapWidth = if (w.mapWidth > 0) w.mapWidth else 20
        mapHeight = if (w.mapHeight > 0) w.mapHeight else 20
        routeLocked = w.routeLocked
        battleEnv = w.battleEnv.ifBlank { "tall_grass" }
        starterChoices = w.startersList
        party = w.partyList
        bag = w.bagList
        badges = w.badgesList
        money = w.money
        hiddenFlags.clear()
        hiddenFlags.addAll(w.hiddenFlagsList)
        visitedMaps.clear()
        visitedMaps.addAll(w.visitedMapsList)
        if (w.dayPhase.isNotBlank()) dayPhase = w.dayPhase
        surfing = w.self.surfing
        biking = w.self.biking
        chatLog.clear()
        chatLog.addAll(w.recentChatList)
        feedLog.clear()
        feedLog.addAll(w.recentFeedList)
        replaceRemotePlayers(w.playersInMapList)
        pendingEvents.add(GameEvent.WelcomeReceived)
    }

    fun applyMoveAck(ack: Pokemno.MoveAck) {
        val current = selfChar
        if (current != null) {
            selfChar = current.toBuilder()
                .setMapId(ack.mapId)
                .setX(ack.x)
                .setY(ack.y)
                .setFacing(ack.facing)
                .build()
        }
        val changed = ack.mapChanged || ack.mapId != mapId
        mapId = ack.mapId
        if (ack.mapName.isNotBlank()) mapName = ack.mapName
        if (ack.musicId.isNotBlank()) musicId = ack.musicId
        if (ack.mapWidth > 0) mapWidth = ack.mapWidth
        if (ack.mapHeight > 0) mapHeight = ack.mapHeight
        if (ack.battleEnv.isNotBlank()) battleEnv = ack.battleEnv
        if (ack.onlineCount > 0) onlineCount = ack.onlineCount
        routeLocked = ack.routeLocked
        surfing = ack.surfing
        biking = ack.biking
        if (ack.dayPhase.isNotBlank()) dayPhase = ack.dayPhase
        if (ack.visitedMapsCount > 0) {
            visitedMaps.addAll(ack.visitedMapsList)
        }
        if (ack.hiddenFlagsCount > 0) {
            hiddenFlags.clear()
            hiddenFlags.addAll(ack.hiddenFlagsList)
        }
        if (changed) {
            replaceRemotePlayers(ack.playersInMapList)
        }
        pendingEvents.add(GameEvent.MoveAckReceived(ack))
    }

    fun applyPlayerMoved(moved: Pokemno.PlayerMoved) {
        val p = moved.player
        if (p.userId == session?.userId) return
        if (p.mapId != mapId) {
            remotePlayers.remove(p.userId)
            return
        }
        val avatar = if (p.hasAvatar() && p.avatar.base.isNotBlank()) p.avatar else AvatarPalettePresets.defaultStyle()
        val existing = remotePlayers[p.userId]
        if (existing != null && existing.mapId == p.mapId) {
            existing.running = p.running
            existing.surfing = p.surfing
            existing.biking = p.biking
            existing.inBattle = p.inBattle
            if (existing.x != p.x || existing.y != p.y) {
                val md = kotlin.math.abs(p.x - existing.x) + kotlin.math.abs(p.y - existing.y)
                if (md > 2) {
                    existing.x = p.x
                    existing.y = p.y
                    existing.facing = p.facing
                    existing.stepInterp.snapTo(p.x, p.y)
                    existing.snapFollowerBehind()
                } else {
                    val stepDx = p.x - existing.x
                    val stepDy = p.y - existing.y
                    existing.followerX = existing.x
                    existing.followerY = existing.y
                    existing.followerFacing = when {
                        stepDx > 0 -> Pokemno.Direction.DIRECTION_RIGHT
                        stepDx < 0 -> Pokemno.Direction.DIRECTION_LEFT
                        stepDy > 0 -> Pokemno.Direction.DIRECTION_DOWN
                        stepDy < 0 -> Pokemno.Direction.DIRECTION_UP
                        else -> p.facing
                    }
                    existing.followerInterp.startStep(existing.followerX, existing.followerY, p.running, false, p.biking, false)
                    existing.followerAnimTimer = existing.followerInterp.duration
                    existing.followerStep = existing.followerInterp.stepParity
                    existing.followerVisible = true
                    existing.x = p.x
                    existing.y = p.y
                    existing.facing = p.facing
                    existing.stepInterp.startStep(p.x, p.y, p.running, p.surfing, p.biking, md == 2)
                }
                existing.walkTimer = existing.stepInterp.duration
            } else {
                existing.facing = p.facing
            }
            existing.avatar = avatar
            existing.leadSpeciesId = p.leadSpeciesId
            existing.leadIsShiny = p.leadIsShiny
        } else {
            remotePlayers[p.userId] = RemotePlayer(
                id = p.id,
                userId = p.userId,
                username = p.username,
                mapId = p.mapId,
                x = p.x,
                y = p.y,
                facing = p.facing,
                renderX = p.x.toFloat(),
                renderY = p.y.toFloat(),
                avatar = avatar,
                running = p.running,
                leadSpeciesId = p.leadSpeciesId,
                leadIsShiny = p.leadIsShiny,
                surfing = p.surfing,
                biking = p.biking,
                inBattle = p.inBattle,
            ).apply { snapFollowerBehind() }
        }
    }

    fun applyPlayerLeft(userId: String) {
        if (remotePlayers.remove(userId) != null) {
            onlineCount = maxOf(1, onlineCount - 1)
        }
    }

    fun applyAvatarUpdated(ev: Pokemno.AvatarUpdated) {
        if (ev.userId == session?.userId) {
            selfAvatar = ev.avatar
        } else {
            remotePlayers[ev.userId]?.avatar = ev.avatar
        }
        pendingEvents.add(GameEvent.AvatarUpdated(ev.userId, ev.avatar))
    }

    fun applyInventoryUpdate(upd: Pokemno.InventoryUpdate) {
        if (upd.bagCount >= 0) bag = upd.bagList
        if (upd.partyCount > 0) party = upd.partyList
        if (upd.money >= 0) money = upd.money
        if (upd.hiddenFlagsCount > 0) {
            hiddenFlags.addAll(upd.hiddenFlagsList)
        }
        pendingEvents.add(GameEvent.InventoryUpdated)
    }

    fun applyChat(msg: Pokemno.ChatBroadcast) {
        chatLog.add(msg)
        while (chatLog.size > 40) chatLog.removeAt(0)
        pendingEvents.add(GameEvent.ChatAdded(msg))
    }

    fun applyFeed(feed: Pokemno.FeedBroadcast) {
        feedLog.add(feed)
        while (feedLog.size > 25) feedLog.removeAt(0)
        pendingEvents.add(GameEvent.FeedAdded(feed))
    }

    fun applyStarterOptions(opts: Pokemno.StarterOptions) {
        starterChoices = opts.choicesList
        pendingEvents.add(GameEvent.StarterOptionsReceived(opts.choicesList))
    }

    fun applyStarterChosen(chosen: Pokemno.StarterChosen) {
        starterChoices = emptyList()
        val current = selfChar
        if (current != null) {
            selfChar = current.toBuilder().setHasStarter(true).build()
        }
        party = listOf(chosen.pokemon)
        pendingEvents.add(GameEvent.StarterChosen(chosen.pokemon))
    }

    fun applyBattleState(state: Pokemno.BattleState) {
        activeBattle = state
        if (state.partyCount > 0) party = state.partyList
        if (state.bagCount >= 0) bag = state.bagList
        if (state.badgesCount > 0) badges = state.badgesList
        if (state.money >= 0) money = state.money
        if (state.battleEnv.isNotBlank()) battleEnv = state.battleEnv
        if (state.kind == Pokemno.BattleKind.BATTLE_KIND_WILD &&
            (state.outcome == Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT ||
                state.outcome == Pokemno.BattleOutcome.BATTLE_OUTCOME_WON ||
                state.outcome == Pokemno.BattleOutcome.BATTLE_OUTCOME_FLED)
        ) {
            if (!state.shinyClauseActive) routeLocked = true
        }
        pendingEvents.add(GameEvent.BattleUpdated(state))
    }

    fun applyDialog(dialog: Pokemno.DialogMessage) {
        lastDialog = dialog
        pendingEvents.add(
            GameEvent.DialogReceived(
                speaker = dialog.speaker,
                text = dialog.text,
                fxKind = dialog.fxKind,
                fxX = dialog.fxX,
                fxY = dialog.fxY,
                npcId = dialog.npcId,
            ),
        )
    }
}
