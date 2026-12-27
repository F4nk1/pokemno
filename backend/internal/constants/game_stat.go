// PBH Ref: include/constants/game_stat.h
package constants

// GameStat identifica los contadores persistentes de estadísticas de partida del jugador.
type GameStat uint8

const (
	GameStatSavedGame GameStat = iota
	GameStatFirstHOFPlayTime
	GameStatStartedTrends
	GameStatPlantedBerries
	GameStatTradedBikes
	GameStatSteps
	GameStatGotInterviewed
	GameStatTotalBattles
	GameStatWildBattles
	GameStatTrainerBattles
	GameStatEnteredHOF
	GameStatPokemonCaptures
	GameStatFishingEncounters
	GameStatHatchedEggs
	GameStatEvolvedPokemon
	GameStatUsedPokecenter
	GameStatRestedAtHome
	GameStatEnteredSafariZone
	GameStatUsedCut
	GameStatUsedRockSmash
	GameStatMovedSecretBase
	GameStatPokemonTrades
	GameStatUnknown22
	GameStatLinkBattleWins
	GameStatLinkBattleLosses
	GameStatLinkBattleDraws
	GameStatUsedSplash
	GameStatUsedStruggle
	GameStatSlotJackpots
	GameStatConsecutiveRouletteWins
	GameStatEnteredBattleTower
	GameStatUnknown31
	GameStatBattleTowerSinglesStreak
	GameStatPokeblocks
	GameStatPokeblocksWithFriends
	GameStatWonLinkContest
	GameStatEnteredContest
	GameStatWonContest
	GameStatShopped
	GameStatUsedItemfinder
	GameStatGotRainedOn
	GameStatCheckedPokedex
	GameStatReceivedRibbons
	GameStatJumpedDownLedges
	GameStatWatchedTV
	GameStatCheckedClock
	GameStatWonPokemonLottery
	GameStatUsedDaycare
	GameStatRodeCableCar
	GameStatEnteredHotSprings
	GameStatNumUnionRoomBattles
	GameStatPlayedBerryCrush
	GameStatDexNavScanned
	GameStatUsedHeadbutt

	NumUsedGameStats
	NumGameStats GameStat = 64
)