// PBH Ref: include/trainer_card.h, include/new_game.h, include/hall_of_fame.h, include/battle_frontier.h, include/contest.h
// Puertos de desacoplo de P09 (player) hacia fases futuras P10 (frontier) y P11 (contest).
// --- cuidado revisar por ser implementacion de IA
package player

import (
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// FrontierPlayerPort desacopla dependencias de P10 (Battle Frontier) consumidas por
// TrainerCard y NewGameInitData (PBH: gSaveBlock2Ptr->frontier, ResetAllApprenticeData,
// ClearRankingHallRecords, ResetTrainerHillResults).
type FrontierPlayerPort interface {
	CardBattlePoints() uint16
	ClearFrontierRecord()
	ResetAllApprenticeData()
	ClearRankingHallRecords()
	ResetTrainerHillResults()
}

// ContestPlayerPort desacopla dependencias de P11 (Concursos y Pokécubos) consumidas por
// TrainerCard y NewGameInitData (PBH: CountPlayerMuseumPaintings, ClearAllContestWinnerPics,
// ClearPokeblocks, ResetContestLinkResults, ResetLinkContestBoolean).
type ContestPlayerPort interface {
	CountPlayerMuseumPaintings() uint8
	ClearAllContestWinnerPics()
	ClearPokeblocks()
	ResetContestLinkResults()
	ResetLinkContestBoolean()
}

// HallOfFameStorePort permite a player/hall_of_fame y post_battle_event_funcs
// leer/persistir registros del Hall of Fame sin importar el paquete persistence.
type HallOfFameStorePort interface {
	LoadHallOfFameTeams() (HallOfFameRecords, bool, error)
	SaveHallOfFameTeams(records HallOfFameRecords) error
}

// Verificaciones en tiempo de compilación de contratos P07 y P08.
var (
	_ wstate.PlayerProfilePort = (*Profile)(nil)
	_ bstate.SavePort          = (*Profile)(nil)
)
