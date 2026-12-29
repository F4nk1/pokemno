// PBH Ref: src/battle_records.c, include/battle_records.h
// Lógica pura de servidor para registros de combate multijugador (LinkBattleRecords).
// Nota de portado: se descarta la UI GBA de ventanas/tilesets/paletas (ShowLinkBattleRecords,
// ShowTrainerHillRecords, sTrainerHillWindowTileset/Palette/Tilemap).
package setup

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

const (
	// LinkBattleRecordsCount es el máximo de historiales almacenados por jugador (PBH: LINK_B_RECORDS_COUNT = 5).
	LinkBattleRecordsCount = 5
	// LinkBattleRecordMaxCount es el tope por contador de victorias/derrotas/empates (PBH: 9999).
	LinkBattleRecordMaxCount uint16 = 9999
)

// ClearLinkBattleRecord reinicia a cero un registro individual (PBH: ClearLinkBattleRecord en src/battle_records.c:88-96).
func ClearLinkBattleRecord(record *state.LinkBattleRecord) {
	if record == nil {
		return
	}
	*record = state.LinkBattleRecord{}
}

// ClearPlayerLinkBattleRecords borra los 5 registros de combate link y reinicia los GameStats asociados
// (PBH: ClearPlayerLinkBattleRecords + ClearLinkBattleRecords en src/battle_records.c:98-108, 224-229).
func ClearPlayerLinkBattleRecords(save state.SavePort, world state.WorldPort) {
	if save != nil {
		if recs := save.GetLinkBattleRecords(); recs != nil {
			for i := range recs.Entries {
				ClearLinkBattleRecord(&recs.Entries[i])
			}
		}
	}
	if world != nil {
		world.SetGameStat(constants.GameStatLinkBattleWins, 0)
		world.SetGameStat(constants.GameStatLinkBattleLosses, 0)
		world.SetGameStat(constants.GameStatLinkBattleDraws, 0)
	}
}

// GetLinkBattleRecordTotalBattles devuelve el total de combates disputados contra ese rival
// (PBH: GetLinkBattleRecordTotalBattles en src/battle_records.c:110-113).
func GetLinkBattleRecordTotalBattles(record *state.LinkBattleRecord) int32 {
	if record == nil {
		return 0
	}
	return int32(record.Wins) + int32(record.Losses) + int32(record.Draws)
}

// FindLinkBattleRecord busca un rival por nombre y trainerID devolviendo su índice [0..4] o 5 si no existe
// (PBH: FindLinkBattleRecord en src/battle_records.c:115-126).
func FindLinkBattleRecord(records *state.LinkBattleRecords, name string, trainerID uint16) int {
	if records == nil {
		return LinkBattleRecordsCount
	}
	for i := 0; i < LinkBattleRecordsCount; i++ {
		if records.Entries[i].Name == name && records.Entries[i].TrainerID == trainerID {
			return i
		}
	}
	return LinkBattleRecordsCount
}

// SortLinkBattleRecords ordena las 5 entradas en orden descendente por total de combates
// replicando exactamente el bucle de intercambio de PBH (src/battle_records.c:128-152).
func SortLinkBattleRecords(records *state.LinkBattleRecords) {
	if records == nil {
		return
	}
	for i := LinkBattleRecordsCount - 1; i > 0; i-- {
		for j := i - 1; j >= 0; j-- {
			totalI := GetLinkBattleRecordTotalBattles(&records.Entries[i])
			totalJ := GetLinkBattleRecordTotalBattles(&records.Entries[j])
			if totalI > totalJ {
				records.Entries[i], records.Entries[j] = records.Entries[j], records.Entries[i]
			}
		}
	}
}

// UpdateLinkBattleRecord incrementa victorias, derrotas o empates acotado a 9999
// (PBH: UpdateLinkBattleRecord en src/battle_records.c:154-175).
func UpdateLinkBattleRecord(record *state.LinkBattleRecord, battleOutcome constants.BattleOutcome) {
	if record == nil {
		return
	}
	switch battleOutcome {
	case constants.BOutcomeWon:
		if record.Wins < LinkBattleRecordMaxCount {
			record.Wins++
		}
	case constants.BOutcomeLost:
		if record.Losses < LinkBattleRecordMaxCount {
			record.Losses++
		}
	case constants.BOutcomeDrew:
		if record.Draws < LinkBattleRecordMaxCount {
			record.Draws++
		}
	}
}

// UpdateLinkBattleGameStats actualiza GAME_STAT_LINK_BATTLE_{WINS,LOSSES,DRAWS} acotado a 9999
// (PBH: UpdateLinkBattleGameStats en src/battle_records.c:177-199).
func UpdateLinkBattleGameStats(world state.WorldPort, battleOutcome constants.BattleOutcome) {
	if world == nil {
		return
	}
	var stat constants.GameStat
	switch battleOutcome {
	case constants.BOutcomeWon:
		stat = constants.GameStatLinkBattleWins
	case constants.BOutcomeLost:
		stat = constants.GameStatLinkBattleLosses
	case constants.BOutcomeDrew:
		stat = constants.GameStatLinkBattleDraws
	default:
		return
	}
	if world.GetGameStat(stat) < uint32(LinkBattleRecordMaxCount) {
		world.IncrementGameStat(stat)
	}
}

// UpdatePlayerLinkBattleRecords actualiza los registros de combate link, estadísticas globales y tarjeta de entrenador,
// omitiendo la actualización si el combate ocurrió en Sala Unión
// (PBH: UpdatePlayerLinkBattleRecords + UpdateLinkBattleRecords en src/battle_records.c:201-221, 250-280).
func UpdatePlayerLinkBattleRecords(
	save state.SavePort,
	world state.WorldPort,
	opponentName string,
	opponentTrainerID uint16,
	opponentLanguage constants.Language,
	battleOutcome constants.BattleOutcome,
) {
	if world != nil && world.InUnionRoom() {
		return
	}

	if save != nil {
		switch battleOutcome {
		case constants.BOutcomeWon:
			save.IncrementTrainerCardWins(false)
		case constants.BOutcomeLost:
			save.IncrementTrainerCardLosses(false)
		}
	}

	UpdateLinkBattleGameStats(world, battleOutcome)

	if save == nil {
		return
	}
	records := save.GetLinkBattleRecords()
	if records == nil {
		return
	}

	SortLinkBattleRecords(records)
	idx := FindLinkBattleRecord(records, opponentName, opponentTrainerID)
	if idx == LinkBattleRecordsCount {
		idx = LinkBattleRecordsCount - 1
		ClearLinkBattleRecord(&records.Entries[idx])
		records.Entries[idx].Name = opponentName
		records.Entries[idx].TrainerID = opponentTrainerID
		records.Entries[idx].Language = opponentLanguage
	}
	UpdateLinkBattleRecord(&records.Entries[idx], battleOutcome)
	SortLinkBattleRecords(records)
}
