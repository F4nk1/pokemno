// PBH Ref: include/pokemon.h, src/pokemon.c (gestión de movimientos y PP)
package entity

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// CalculatePPWithBonus calcula los PP máximos de un movimiento aplicando los PP Up del slot (PBH: CalculatePPWithBonus).
func CalculatePPWithBonus(snap *catalog.CatalogSnapshot, move constants.Move, ppBonuses uint8, moveIndex uint8) uint8 {
	if moveIndex >= constants.MaxMonMoves {
		return 0
	}
	basePP := uint32(snap.GetMovePP(move))
	bonusCount := uint32((ppUpGetMask[moveIndex] & ppBonuses) >> (2 * moveIndex))
	return uint8(basePP + ((basePP * 20 * bonusCount) / 100))
}

// RemoveBoxMonPPBonus elimina los bonificadores de PP Up de un slot en BoxPokemon (PBH: RemoveBoxMonPPBonus).
func RemoveBoxMonPPBonus(boxMon *BoxPokemon, moveIndex uint8) {
	if boxMon == nil || moveIndex >= constants.MaxMonMoves {
		return
	}
	boxMon.PPBonuses &= ppUpClearMask[moveIndex]
}

// RemoveMonPPBonus elimina los bonificadores de PP Up de un slot en Pokemon (PBH: RemoveMonPPBonus).
func RemoveMonPPBonus(mon *Pokemon, moveIndex uint8) {
	if mon == nil {
		return
	}
	RemoveBoxMonPPBonus(&mon.Box, moveIndex)
}

// BoxMonRestorePP restaura al máximo (con PP Ups) los PP de todos los movimientos conocidos (PBH: BoxMonRestorePP).
func BoxMonRestorePP(boxMon *BoxPokemon, snap *catalog.CatalogSnapshot) {
	if boxMon == nil {
		return
	}
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if boxMon.Moves[i] != constants.MoveNone {
			boxMon.PP[i] = CalculatePPWithBonus(snap, boxMon.Moves[i], boxMon.PPBonuses, i)
		}
	}
}

// MonRestorePP restaura los PP de todos los movimientos de un Pokemon (PBH: MonRestorePP).
func MonRestorePP(mon *Pokemon, snap *catalog.CatalogSnapshot) {
	if mon == nil {
		return
	}
	BoxMonRestorePP(&mon.Box, snap)
}

// GiveMoveToBoxMon añade un movimiento al primer hueco libre de un BoxPokemon (PBH: GiveMoveToBoxMon).
// Devuelve uint16(move) si se añadió, constants.MonAlreadyKnowsMove si ya lo conocía,
// o constants.MonHasMaxMoves si los 4 slots están ocupados.
func GiveMoveToBoxMon(boxMon *BoxPokemon, snap *catalog.CatalogSnapshot, move constants.Move) uint16 {
	if boxMon == nil {
		return constants.MonHasMaxMoves
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		existing := boxMon.Moves[i]
		if existing == constants.MoveNone {
			boxMon.Moves[i] = move
			boxMon.PP[i] = snap.GetMovePP(move)
			return uint16(move)
		}
		if existing == move {
			return constants.MonAlreadyKnowsMove
		}
	}
	return constants.MonHasMaxMoves
}

// GiveMoveToMon añade un movimiento al primer hueco libre de un Pokemon (PBH: GiveMoveToMon).
func GiveMoveToMon(mon *Pokemon, snap *catalog.CatalogSnapshot, move constants.Move) uint16 {
	if mon == nil {
		return constants.MonHasMaxMoves
	}
	return GiveMoveToBoxMon(&mon.Box, snap, move)
}

// SetBoxMonMoveSlot asigna un movimiento y sus PP base en un slot concreto (PBH: SetBoxMonMoveSlot).
func SetBoxMonMoveSlot(boxMon *BoxPokemon, snap *catalog.CatalogSnapshot, move constants.Move, slot uint8) {
	if boxMon == nil || slot >= constants.MaxMonMoves {
		return
	}
	boxMon.Moves[slot] = move
	boxMon.PP[slot] = snap.GetMovePP(move)
}

// SetMonMoveSlot asigna un movimiento y sus PP base en un slot concreto de Pokemon (PBH: SetMonMoveSlot).
func SetMonMoveSlot(mon *Pokemon, snap *catalog.CatalogSnapshot, move constants.Move, slot uint8) {
	if mon == nil {
		return
	}
	SetBoxMonMoveSlot(&mon.Box, snap, move, slot)
}

// SetMonMoveSlotKeepPP cambia el movimiento de un slot conservando el mínimo entre los PP actuales
// y los nuevos PP máximos con bonus (PBH: SetMonMoveSlot_KeepPP).
func SetMonMoveSlotKeepPP(mon *Pokemon, snap *catalog.CatalogSnapshot, move constants.Move, slot uint8) {
	if mon == nil || slot >= constants.MaxMonMoves {
		return
	}
	currPP := mon.Box.PP[slot]
	newPP := CalculatePPWithBonus(snap, move, mon.Box.PPBonuses, slot)
	finalPP := currPP
	if newPP < finalPP {
		finalPP = newPP
	}
	mon.Box.Moves[slot] = move
	mon.Box.PP[slot] = finalPP
}

func getSpeciesLevelUpLearnset(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []model.LevelUpMove {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return nil
	}
	if ls := snap.Species[s].LevelUpLearnset; len(ls) > 0 {
		return ls
	}
	return snap.Species[constants.SpeciesNone].LevelUpLearnset
}

// GiveBoxMonInitialMoveset rellena los hasta 4 movimientos iniciales más recientes por nivel (PBH: GiveBoxMonInitialMoveset).
func GiveBoxMonInitialMoveset(boxMon *BoxPokemon, snap *catalog.CatalogSnapshot) {
	if boxMon == nil {
		return
	}
	species := boxMon.EffectiveSpecies()
	level := uint16(GetLevelFromBoxMonExp(snap, boxMon))
	learnset := getSpeciesLevelUpLearnset(snap, species)

	var moves [constants.MaxMonMoves]constants.Move
	var addedMoves uint8

	for _, entry := range learnset {
		if entry.Move == constants.Move(constants.LevelUpMoveEnd) {
			break
		}
		if entry.Level > level {
			break
		}
		if entry.Level == 0 {
			continue
		}

		alreadyKnown := false
		for j := uint8(0); j < addedMoves; j++ {
			if moves[j] == entry.Move {
				alreadyKnown = true
				break
			}
		}
		if !alreadyKnown {
			if addedMoves < constants.MaxMonMoves {
				moves[addedMoves] = entry.Move
				addedMoves++
			} else {
				for j := 0; j < constants.MaxMonMoves-1; j++ {
					moves[j] = moves[j+1]
				}
				moves[constants.MaxMonMoves-1] = entry.Move
			}
		}
	}

	for i := 0; i < constants.MaxMonMoves; i++ {
		boxMon.Moves[i] = moves[i]
		boxMon.PP[i] = snap.GetMovePP(moves[i])
	}
}

// GiveMonInitialMoveset rellena los movimientos iniciales de un Pokemon (PBH: GiveMonInitialMoveset).
func GiveMonInitialMoveset(mon *Pokemon, snap *catalog.CatalogSnapshot) {
	if mon == nil {
		return
	}
	GiveBoxMonInitialMoveset(&mon.Box, snap)
}

// GiveBoxMonDefaultMove asigna al slot indicado el último movimiento por nivel no presente en slots anteriores (PBH: GiveBoxMonDefaultMove).
func GiveBoxMonDefaultMove(boxMon *BoxPokemon, snap *catalog.CatalogSnapshot, slot uint8) {
	if boxMon == nil || slot >= constants.MaxMonMoves {
		return
	}
	species := boxMon.EffectiveSpecies()
	learnset := getSpeciesLevelUpLearnset(snap, species)
	level := uint16(GetLevelFromBoxMonExp(snap, boxMon))
	move := constants.MoveNone

	for _, entry := range learnset {
		if entry.Move == constants.Move(constants.LevelUpMoveEnd) {
			break
		}
		if entry.Level > level {
			break
		}
		if entry.Level == 0 {
			continue
		}
		alreadyKnown := false
		for j := uint8(0); j < slot; j++ {
			if boxMon.Moves[j] == entry.Move {
				alreadyKnown = true
				break
			}
		}
		if !alreadyKnown {
			move = entry.Move
		}
	}

	boxMon.Moves[slot] = move
	boxMon.PP[slot] = snap.GetMovePP(move)
}

// GiveMonDefaultMove asigna el movimiento por defecto al slot de un Pokemon (PBH: GiveMonDefaultMove).
func GiveMonDefaultMove(mon *Pokemon, snap *catalog.CatalogSnapshot, slot uint8) {
	if mon == nil {
		return
	}
	GiveBoxMonDefaultMove(&mon.Box, snap, slot)
}

// DeleteFirstMoveAndGiveMoveToBoxMon desplaza los movimientos hacia la izquierda (y ppBonuses >> 2)
// y coloca move en el último slot (PBH: DeleteFirstMoveAndGiveMoveToBoxMon).
func DeleteFirstMoveAndGiveMoveToBoxMon(boxMon *BoxPokemon, snap *catalog.CatalogSnapshot, move constants.Move) {
	if boxMon == nil {
		return
	}
	for i := 0; i < constants.MaxMonMoves-1; i++ {
		boxMon.Moves[i] = boxMon.Moves[i+1]
		boxMon.PP[i] = boxMon.PP[i+1]
	}
	boxMon.PPBonuses >>= 2
	boxMon.Moves[constants.MaxMonMoves-1] = move
	boxMon.PP[constants.MaxMonMoves-1] = snap.GetMovePP(move)
}

// DeleteFirstMoveAndGiveMoveToMon desplaza los movimientos de un Pokemon e inserta move al final (PBH: DeleteFirstMoveAndGiveMoveToMon).
func DeleteFirstMoveAndGiveMoveToMon(mon *Pokemon, snap *catalog.CatalogSnapshot, move constants.Move) {
	if mon == nil {
		return
	}
	DeleteFirstMoveAndGiveMoveToBoxMon(&mon.Box, snap, move)
}

// MoveLearnIterator encapsula el cursor de aprendizaje por nivel/evolución
// (sustituye a las globales sLearningMoveTableID y gMoveToLearn de src/pokemon.c sin estado mutable global).
type MoveLearnIterator struct {
	TableIndex  int
	MoveToLearn constants.Move
}

// TryLearningNewMoveAtLevel intenta enseñar el siguiente movimiento aprendido al nivel dado (PBH: MonTryLearningNewMoveAtLevel).
// Devuelve (uint16(move) | MonAlreadyKnowsMove | MonHasMaxMoves | 0, moveToLearn).
func (it *MoveLearnIterator) TryLearningNewMoveAtLevel(mon *Pokemon, snap *catalog.CatalogSnapshot, firstMove bool, level uint32) (uint16, constants.Move) {
	if mon == nil {
		return 0, constants.MoveNone
	}
	species := mon.Box.EffectiveSpecies()
	learnset := getSpeciesLevelUpLearnset(snap, species)

	if firstMove {
		it.TableIndex = 0
		for it.TableIndex < len(learnset) && uint32(learnset[it.TableIndex].Level) != level {
			if learnset[it.TableIndex].Move == constants.Move(constants.LevelUpMoveEnd) {
				return 0, constants.MoveNone
			}
			it.TableIndex++
		}
		if it.TableIndex >= len(learnset) || learnset[it.TableIndex].Move == constants.Move(constants.LevelUpMoveEnd) {
			return 0, constants.MoveNone
		}
	}

	if it.TableIndex >= len(learnset) || learnset[it.TableIndex].Move == constants.Move(constants.LevelUpMoveEnd) {
		return 0, constants.MoveNone
	}

	// Evitar reaprender el movimiento base (ej. Cabeza de Hierro) si el Pokémon ya conoce
	// su movimiento transformado de forma de batalla (ej. Tajo Supremo / Embate Supremo).
	formChanges := getSpeciesFormChanges(snap, species)
	for _, fc := range formChanges {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		if fc.Method == constants.FormChangeEndBattle && learnset[it.TableIndex].Move == constants.Move(fc.Param3) {
			for j := 0; j < constants.MaxMonMoves; j++ {
				if constants.Move(fc.Param2) == mon.Box.Moves[j] {
					return 0, constants.MoveNone
				}
			}
		}
	}

	if uint32(learnset[it.TableIndex].Level) == level {
		it.MoveToLearn = learnset[it.TableIndex].Move
		it.TableIndex++
		return GiveMoveToMon(mon, snap, it.MoveToLearn), it.MoveToLearn
	}
	return 0, constants.MoveNone
}

// TryLearningNewMove intenta enseñar el siguiente movimiento aprendido al nivel actual del Pokémon (PBH: MonTryLearningNewMove).
func (it *MoveLearnIterator) TryLearningNewMove(mon *Pokemon, snap *catalog.CatalogSnapshot, firstMove bool) (uint16, constants.Move) {
	if mon == nil {
		return 0, constants.MoveNone
	}
	return it.TryLearningNewMoveAtLevel(mon, snap, firstMove, uint32(mon.Level))
}

// TryLearningNewMoveEvolution intenta enseñar movimientos de nivel 0 (evolución) o del nivel actual
// respetando P_EVOLUTION_LEVEL_1_LEARN (PBH: MonTryLearningNewMoveEvolution).
func (it *MoveLearnIterator) TryLearningNewMoveEvolution(mon *Pokemon, snap *catalog.CatalogSnapshot, pokeCfg config.PokemonConfig, firstMove bool) (uint16, constants.Move) {
	if mon == nil {
		return 0, constants.MoveNone
	}
	species := mon.Box.EffectiveSpecies()
	level := uint16(mon.Level)
	learnset := getSpeciesLevelUpLearnset(snap, species)

	if firstMove {
		it.TableIndex = 0
	}
	for it.TableIndex < len(learnset) && learnset[it.TableIndex].Move != constants.Move(constants.LevelUpMoveEnd) {
		entry := learnset[it.TableIndex]
		if (entry.Level == 0 || entry.Level == level) && !(pokeCfg.EvolutionLevel1Learn >= constants.Gen8 && entry.Level == 1) {
			it.MoveToLearn = entry.Move
			it.TableIndex++
			return GiveMoveToMon(mon, snap, it.MoveToLearn), it.MoveToLearn
		}
		it.TableIndex++
	}
	return 0, constants.MoveNone
}

// GetLevelUpMovesBySpecies devuelve hasta MaxLevelUpMoves movimientos del learnset por nivel (PBH: GetLevelUpMovesBySpecies).
func GetLevelUpMovesBySpecies(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []constants.Move {
	learnset := getSpeciesLevelUpLearnset(snap, species)
	moves := make([]constants.Move, 0, min(len(learnset), constants.MaxLevelUpMoves))
	for _, entry := range learnset {
		if len(moves) >= constants.MaxLevelUpMoves || entry.Move == constants.Move(constants.LevelUpMoveEnd) {
			break
		}
		moves = append(moves, entry.Move)
	}
	return moves
}

// CanLearnTeachableMove comprueba si la especie puede aprender move mediante MT/MO/Tutor (PBH: CanLearnTeachableMove).
func CanLearnTeachableMove(snap *catalog.CatalogSnapshot, species constants.SpeciesID, move constants.Move) bool {
	if species == constants.SpeciesEgg || snap == nil {
		return false
	}
	s := SanitizeSpeciesID(snap, species)
	learnset := snap.Species[s].TeachableLearnset
	if len(learnset) == 0 {
		learnset = snap.Species[constants.SpeciesNone].TeachableLearnset
	}
	for _, m := range learnset {
		if m == constants.MoveUnavailable {
			break
		}
		if m == move {
			return true
		}
	}
	return false
}

// IsMoveHM indica si move es una de las 8 MOs definidas en FOREACH_HM (PBH: IsMoveHM).
func IsMoveHM(move constants.Move) bool {
	for _, hm := range constants.HMMoves() {
		if move == hm {
			return true
		}
	}
	return false
}

// CannotForgetMove indica si un movimiento no puede olvidarse normalmente según P_CAN_FORGET_HIDDEN_MOVE (PBH: CannotForgetMove).
func CannotForgetMove(move constants.Move, pokeCfg config.PokemonConfig) bool {
	if pokeCfg.CanForgetHiddenMove {
		return false
	}
	return IsMoveHM(move)
}

// BoxMonKnowsMove comprueba si un BoxPokemon conoce el movimiento indicado.
func BoxMonKnowsMove(boxMon *BoxPokemon, move constants.Move) bool {
	if boxMon == nil || move == constants.MoveNone {
		return false
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		if boxMon.Moves[i] == move {
			return true
		}
	}
	return false
}

// MonKnowsMove comprueba si un Pokemon conoce el movimiento indicado (PBH: MonKnowsMove).
func MonKnowsMove(mon *Pokemon, move constants.Move) bool {
	if mon == nil {
		return false
	}
	return BoxMonKnowsMove(&mon.Box, move)
}
