package com.pokemno.client.ui

import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.PokemnoGame
import pokemno.v1.Pokemno

/** Facade delegating social, PC, Pokédex, profile, shop, PvP, and trade modal builders. */
object SocialModals {
    fun buildShopModal(
        game: PokemnoGame,
        shop: Pokemno.ShopOpened,
        onBuy: (String, Int) -> Unit,
        onSell: (String, Int) -> Unit = { _, _ -> },
        onClose: () -> Unit,
    ): Table = ShopAndTradeModals.buildShopModal(game, shop, onBuy, onSell, onClose)

    fun buildPcModal(
        game: PokemnoGame,
        pc: Pokemno.PcState,
        onDeposit: (String) -> Unit,
        onWithdraw: (String) -> Unit,
        onRelease: (String) -> Unit = {},
        onSummary: (Pokemno.PokemonView) -> Unit = {},
        tooltips: FloatingTooltipOverlay? = null,
        onClose: () -> Unit,
    ): Table = PcModal.build(game, pc, onDeposit, onWithdraw, onRelease, onSummary, tooltips, onClose)

    fun buildPokedexModal(
        game: PokemnoGame,
        dex: Pokemno.PokedexState,
        tooltips: FloatingTooltipOverlay? = null,
        onClose: () -> Unit,
    ): Table = PokedexProfileModals.buildPokedexModal(game, dex, tooltips, onClose)

    fun buildProfileModal(game: PokemnoGame, profile: Pokemno.TrainerProfile, onClose: () -> Unit): Table =
        PokedexProfileModals.buildProfileModal(game, profile, onClose)

    fun buildPvpChallengeModal(skin: Skin, chal: Pokemno.PvpChallenge, onAccept: () -> Unit, onDecline: () -> Unit): Table =
        ShopAndTradeModals.buildPvpChallengeModal(skin, chal, onAccept, onDecline)

    fun buildMoveLearnModal(game: PokemnoGame, prompt: Pokemno.MoveLearnPrompt, onChoose: (Int) -> Unit): Table =
        ShopAndTradeModals.buildMoveLearnModal(game, prompt, onChoose)

    fun buildPartyPickerModal(
        game: PokemnoGame,
        title: String,
        actionLabel: String,
        onPick: (Pokemno.PokemonView) -> Unit,
        onClose: () -> Unit,
    ): Table = ShopAndTradeModals.buildPartyPickerModal(game, title, actionLabel, onPick, onClose)

    fun buildPlayersOnlineModal(
        game: PokemnoGame,
        onChallengePvp: (String) -> Unit,
        onTrade: (String) -> Unit,
        onClose: () -> Unit,
    ): Table = ShopAndTradeModals.buildPlayersOnlineModal(game, onChallengePvp, onTrade, onClose)

    fun buildTradeInviteModal(skin: Skin, inv: Pokemno.TradeInvite, onAccept: () -> Unit, onDecline: () -> Unit): Table =
        ShopAndTradeModals.buildTradeInviteModal(skin, inv, onAccept, onDecline)

    fun buildTradeModal(
        game: PokemnoGame,
        tr: Pokemno.TradeState,
        onSelectMon: (String) -> Unit,
        onConfirm: () -> Unit,
        onCancel: () -> Unit,
    ): Table = ShopAndTradeModals.buildTradeModal(game, tr, onSelectMon, onConfirm, onCancel)
}
