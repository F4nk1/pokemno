package com.pokemno.client.domain

import com.pokemno.client.feature.world.StepInterpolator
import pokemno.v1.Pokemno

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
