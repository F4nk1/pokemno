package com.pokemno.client.ui

import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.PokemnoGame
import pokemno.v1.Pokemno

/** Facade preserving backward-compatible modal factory entrypoints across the client. */
object GameModals {
    fun buildPartyHoverCard(game: PokemnoGame, mon: Pokemno.PokemonView): Table =
        PokemonModals.buildPartyHoverCard(game, mon)

    fun buildBagModal(
        game: PokemnoGame,
        tooltips: FloatingTooltipOverlay,
        onUseItem: (Pokemno.ItemView) -> Unit,
        onEquipItem: (Pokemno.ItemView) -> Unit,
        onClose: () -> Unit,
    ): Table = BagModal.build(game, tooltips, onUseItem, onEquipItem, onClose)

    fun buildEscapeMenuModal(
        game: PokemnoGame,
        onParty: () -> Unit,
        onBag: () -> Unit,
        onProfile: () -> Unit,
        onPokedex: () -> Unit,
        onAvatar: () -> Unit,
        onPokenav: () -> Unit,
        onPlayers: () -> Unit,
        onPc: () -> Unit,
        onSettings: () -> Unit,
        onUnstuck: () -> Unit,
        onLogout: () -> Unit,
        onClose: () -> Unit,
    ): Table = SystemModals.buildEscapeMenuModal(
        game, onParty, onBag, onProfile, onPokedex, onAvatar, onPokenav,
        onPlayers, onPc, onSettings, onUnstuck, onLogout, onClose,
    )

    fun buildPokemonSummaryModal(
        game: PokemnoGame,
        mon: Pokemno.PokemonView,
        onRename: (String) -> Unit,
        onClose: () -> Unit,
    ): Table = PokemonModals.buildPokemonSummaryModal(game, mon, onRename, onClose)

    fun buildPokenavModal(game: PokemnoGame, onFly: (String) -> Unit, onClose: () -> Unit): Table =
        SystemModals.buildPokenavModal(game, onFly, onClose)

    fun buildSettingsModal(game: PokemnoGame, onUnstuck: () -> Unit = {}, onClose: () -> Unit): Table =
        SystemModals.buildSettingsModal(game, onUnstuck, onClose)
}
