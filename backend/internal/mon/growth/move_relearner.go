// PBH Ref: include/move_relearner.h, src/move_relearner.c
// Nota de portado ([mixto-grafico]): la máquina de estados visual de GBA (corazones de concurso,
// flechas de scroll, ventanas, fade, callbacks de menú) pertenece al cliente y se descarta;
// aquí se porta íntegramente el cálculo autoritativo de movimientos recordables y su enseñanza.
package growth

import (
	"sort"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// RelearnerContext encapsula las dependencias de datos, configuración y estado del jugador
// requeridas por el Recordador de Movimientos sin globales mutables.
type RelearnerContext struct {
	Snap          *catalog.CatalogSnapshot
	SummaryCfg    config.SummaryScreenConfig
	PokeCfg       config.PokemonConfig
	ItemCfg       config.ItemConfig
	FlagGet       func(constants.FlagID) bool
	HasBagItem    func(item constants.Item, count uint16) bool
	RemoveBagItem func(item constants.Item, count uint16) bool
	TutorMoves    []constants.Move // Opcional: si es nil usa Snap.TutorMoves (PBH: gTutorMoves)
}

func (c RelearnerContext) tutorMovesList() []constants.Move {
	if len(c.TutorMoves) > 0 {
		return c.TutorMoves
	}
	if c.Snap != nil {
		return c.Snap.TutorMoves
	}
	return nil
}

func (c RelearnerContext) flagSet(id constants.FlagID) bool {
	if id == 0 || c.FlagGet == nil {
		return false
	}
	return c.FlagGet(id)
}

// GetTMHMItemAndMove devuelve el par (Item, Move) para un índice de máquina 1..NumTMHMs (PBH: GetTMHMItemId/GetTMHMMoveId).
func GetTMHMItemAndMove(machineIndex uint32) (constants.Item, constants.Move) {
	if machineIndex == 0 || machineIndex > uint32(constants.NumTMHMs) {
		return constants.ItemNone, constants.MoveNone
	}
	idx := uint8(machineIndex)
	return constants.GetTMHMItemId(idx), constants.GetTMHMMoveId(idx)
}

func sortMovesAlphabetically(snap *catalog.CatalogSnapshot, moves []constants.Move) {
	if len(moves) <= 1 || snap == nil {
		return
	}
	sort.SliceStable(moves, func(i, j int) bool {
		return snap.GetMoveName(moves[i]) < snap.GetMoveName(moves[j])
	})
}

// GetRelearnerLevelUpMoves obtiene los movimientos recordables por nivel (y preevoluciones si PreEvoMoves)
// para boxMon (PBH: GetRelearnerLevelUpMoves).
func GetRelearnerLevelUpMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) []constants.Move {
	if boxMon == nil || ctx.Snap == nil {
		return nil
	}
	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return nil
	}

	level := uint16(entity.GetLevelFromBoxMonExp(ctx.Snap, boxMon))
	if ctx.SummaryCfg.EnableAllLevelUpMoves {
		level = constants.MaxLevel
	}

	moves := make([]constants.Move, 0, constants.MaxRelearnerMoves)
	for species != constants.SpeciesNone {
		sp := ctx.Snap.Species[entity.SanitizeSpeciesID(ctx.Snap, species)]
		learnset := sp.LevelUpLearnset
		if len(learnset) == 0 {
			learnset = ctx.Snap.Species[constants.SpeciesNone].LevelUpLearnset
		}

		for i, entry := range learnset {
			if i >= constants.MaxLevelUpMoves || entry.Move == constants.Move(constants.LevelUpMoveEnd) {
				break
			}
			if entry.Level > level {
				break
			}
			if entity.BoxMonKnowsMove(boxMon, entry.Move) {
				continue
			}

			alreadyInList := false
			for _, m := range moves {
				if m == entry.Move {
					alreadyInList = true
					break
				}
			}
			if !alreadyInList {
				moves = append(moves, entry.Move)
			}
		}

		if ctx.SummaryCfg.PreEvoMoves {
			species = entity.GetSpeciesPreEvolution(ctx.Snap, species)
		} else {
			species = constants.SpeciesNone
		}
	}

	if ctx.SummaryCfg.SortMoves {
		sortMovesAlphabetically(ctx.Snap, moves)
	}
	return moves
}

// GetRelearnerEggMoves obtiene los movimientos huevo recordables de la especie base de boxMon (PBH: GetRelearnerEggMoves).
func GetRelearnerEggMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) []constants.Move {
	if boxMon == nil || ctx.Snap == nil {
		return nil
	}
	if !ctx.flagSet(ctx.SummaryCfg.FlagEggMoves) && !ctx.SummaryCfg.EnableMoveRelearners {
		return nil
	}

	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return nil
	}

	for pre := entity.GetSpeciesPreEvolution(ctx.Snap, species); pre != constants.SpeciesNone; pre = entity.GetSpeciesPreEvolution(ctx.Snap, species) {
		species = pre
	}

	eggMoves := ctx.Snap.Species[entity.SanitizeSpeciesID(ctx.Snap, species)].EggMoveLearnset
	if len(eggMoves) == 0 {
		return nil
	}

	moves := make([]constants.Move, 0, len(eggMoves))
	for _, move := range eggMoves {
		if move == constants.MoveUnavailable {
			break
		}
		if !entity.BoxMonKnowsMove(boxMon, move) {
			moves = append(moves, move)
		}
	}

	if ctx.SummaryCfg.SortMoves {
		sortMovesAlphabetically(ctx.Snap, moves)
	}
	return moves
}

// GetRelearnerTMMoves obtiene los movimientos de MT/MO recordables para boxMon (PBH: GetRelearnerTMMoves).
func GetRelearnerTMMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) []constants.Move {
	if boxMon == nil || ctx.Snap == nil {
		return nil
	}
	if !ctx.SummaryCfg.TMMovesRelearner && !ctx.SummaryCfg.EnableMoveRelearners {
		return nil
	}

	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return nil
	}

	moves := make([]constants.Move, 0)
	for i := uint32(0); i < uint32(constants.NumTMHMs); i++ {
		item, move := GetTMHMItemAndMove(i + 1)
		if move == constants.MoveNone {
			continue
		}
		if !ctx.SummaryCfg.EnableAllTMMoves && (ctx.HasBagItem == nil || !ctx.HasBagItem(item, 1)) {
			continue
		}
		if !entity.CanLearnTeachableMove(ctx.Snap, species, move) {
			continue
		}
		if !entity.BoxMonKnowsMove(boxMon, move) {
			moves = append(moves, move)
		}
	}

	if ctx.SummaryCfg.SortMoves {
		sortMovesAlphabetically(ctx.Snap, moves)
	}
	return moves
}

// GetRelearnerTutorMoves obtiene los movimientos de tutor recordables para boxMon (PBH: GetRelearnerTutorMoves).
func GetRelearnerTutorMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) []constants.Move {
	if boxMon == nil || ctx.Snap == nil {
		return nil
	}
	if !ctx.flagSet(ctx.SummaryCfg.FlagTutorMoves) && !ctx.SummaryCfg.EnableMoveRelearners {
		return nil
	}

	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return nil
	}

	moves := make([]constants.Move, 0)
	for _, move := range ctx.tutorMovesList() {
		if move == constants.MoveUnavailable {
			break
		}
		if !entity.CanLearnTeachableMove(ctx.Snap, species, move) {
			continue
		}
		if !entity.BoxMonKnowsMove(boxMon, move) {
			moves = append(moves, move)
		}
	}

	if ctx.SummaryCfg.SortMoves {
		sortMovesAlphabetically(ctx.Snap, moves)
	}
	return moves
}

// GetRelearnableMoves despacha la categoría del recordador solicitada (PBH: CreateLearnableMovesList).
func GetRelearnableMoves(boxMon *entity.BoxPokemon, state constants.MoveRelearnerState, ctx RelearnerContext) []constants.Move {
	switch state {
	case constants.MoveRelearnerEggMoves:
		return GetRelearnerEggMoves(boxMon, ctx)
	case constants.MoveRelearnerTMMoves:
		return GetRelearnerTMMoves(boxMon, ctx)
	case constants.MoveRelearnerTutorMoves:
		return GetRelearnerTutorMoves(boxMon, ctx)
	case constants.MoveRelearnerLevelUpMoves:
		return GetRelearnerLevelUpMoves(boxMon, ctx)
	default:
		return GetRelearnerLevelUpMoves(boxMon, ctx)
	}
}

// HasRelearnerLevelUpMoves indica con cortocircuito si boxMon tiene al menos un movimiento por nivel recordable (PBH: HasRelearnerLevelUpMoves).
func HasRelearnerLevelUpMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) bool {
	if boxMon == nil || ctx.Snap == nil {
		return false
	}
	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return false
	}

	level := uint16(entity.GetLevelFromBoxMonExp(ctx.Snap, boxMon))
	if ctx.SummaryCfg.EnableAllLevelUpMoves {
		level = constants.MaxLevel
	}

	for species != constants.SpeciesNone {
		learnset := entity.GetSpeciesLevelUpLearnset(ctx.Snap, species)
		for i, entry := range learnset {
			if i >= constants.MaxLevelUpMoves || entry.Move == constants.Move(constants.LevelUpMoveEnd) {
				break
			}
			if entry.Level > level {
				break
			}
			if !entity.BoxMonKnowsMove(boxMon, entry.Move) {
				return true
			}
		}
		if ctx.SummaryCfg.PreEvoMoves {
			species = entity.GetSpeciesPreEvolution(ctx.Snap, species)
		} else {
			species = constants.SpeciesNone
		}
	}
	return false
}

// HasRelearnerEggMoves indica con cortocircuito si boxMon tiene al menos un movimiento huevo recordable (PBH: HasRelearnerEggMoves).
func HasRelearnerEggMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) bool {
	if boxMon == nil || ctx.Snap == nil {
		return false
	}
	if !ctx.flagSet(ctx.SummaryCfg.FlagEggMoves) && !ctx.SummaryCfg.EnableMoveRelearners {
		return false
	}
	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return false
	}
	for pre := entity.GetSpeciesPreEvolution(ctx.Snap, species); pre != constants.SpeciesNone; pre = entity.GetSpeciesPreEvolution(ctx.Snap, species) {
		species = pre
	}
	for _, move := range entity.GetSpeciesEggMoves(ctx.Snap, species) {
		if move == constants.MoveUnavailable {
			break
		}
		if !entity.BoxMonKnowsMove(boxMon, move) {
			return true
		}
	}
	return false
}

// HasRelearnerTMMoves indica con cortocircuito si boxMon tiene al menos un movimiento de MT/MO recordable (PBH: HasRelearnerTMMoves).
func HasRelearnerTMMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) bool {
	if boxMon == nil || ctx.Snap == nil {
		return false
	}
	if !ctx.SummaryCfg.TMMovesRelearner && !ctx.SummaryCfg.EnableMoveRelearners {
		return false
	}
	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return false
	}
	for i := uint32(0); i < uint32(constants.NumTMHMs); i++ {
		item, move := GetTMHMItemAndMove(i + 1)
		if move == constants.MoveNone {
			continue
		}
		if !ctx.SummaryCfg.EnableAllTMMoves && (ctx.HasBagItem == nil || !ctx.HasBagItem(item, 1)) {
			continue
		}
		if entity.CanLearnTeachableMove(ctx.Snap, species, move) && !entity.BoxMonKnowsMove(boxMon, move) {
			return true
		}
	}
	return false
}

// HasRelearnerTutorMoves indica con cortocircuito si boxMon tiene al menos un movimiento de tutor recordable (PBH: HasRelearnerTutorMoves).
func HasRelearnerTutorMoves(boxMon *entity.BoxPokemon, ctx RelearnerContext) bool {
	if boxMon == nil || ctx.Snap == nil {
		return false
	}
	if !ctx.flagSet(ctx.SummaryCfg.FlagTutorMoves) && !ctx.SummaryCfg.EnableMoveRelearners {
		return false
	}
	species := boxMon.SpeciesOrEgg()
	if species == constants.SpeciesEgg || species == constants.SpeciesNone {
		return false
	}
	for _, move := range ctx.tutorMovesList() {
		if move == constants.MoveUnavailable {
			break
		}
		if entity.CanLearnTeachableMove(ctx.Snap, species, move) && !entity.BoxMonKnowsMove(boxMon, move) {
			return true
		}
	}
	return false
}

// RemoveRelearnerTMFromBag consume la MT de la bolsa cuando las MTs no son reutilizables,
// EnableAllTMMoves está desactivado, el recordador está en modo MT y el objeto es una MT (no MO)
// (PBH: RemoveRelearnerTMFromBag en src/move_relearner.c:530-539).
func RemoveRelearnerTMFromBag(move constants.Move, state constants.MoveRelearnerState, ctx RelearnerContext) {
	item := constants.GetTMHMItemIdFromMoveId(move)
	if !ctx.ItemCfg.ReusableTMs &&
		!ctx.SummaryCfg.EnableAllTMMoves &&
		state == constants.MoveRelearnerTMMoves &&
		item != constants.ItemNone &&
		constants.GetItemTMHMIndex(item) <= constants.NumTMs &&
		ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}
}

// CanBoxMonRelearnMoves comprueba si boxMon puede recordar algún movimiento en la categoría state (PBH: CanBoxMonRelearnMoves).
func CanBoxMonRelearnMoves(boxMon *entity.BoxPokemon, state constants.MoveRelearnerState, ctx RelearnerContext) bool {
	switch state {
	case constants.MoveRelearnerLevelUpMoves:
		return HasRelearnerLevelUpMoves(boxMon, ctx)
	case constants.MoveRelearnerEggMoves:
		return HasRelearnerEggMoves(boxMon, ctx)
	case constants.MoveRelearnerTMMoves:
		return HasRelearnerTMMoves(boxMon, ctx)
	case constants.MoveRelearnerTutorMoves:
		return HasRelearnerTutorMoves(boxMon, ctx)
	default:
		return false
	}
}

// CanBoxMonRelearnAnyMove comprueba si boxMon tiene movimientos recordables en cualquiera de las 4 categorías (PBH: CanBoxMonRelearnAnyMove).
func CanBoxMonRelearnAnyMove(boxMon *entity.BoxPokemon, ctx RelearnerContext) bool {
	for s := constants.MoveRelearnerLevelUpMoves; s < constants.MoveRelearnerCount; s++ {
		if CanBoxMonRelearnMoves(boxMon, s, ctx) {
			return true
		}
	}
	return false
}

// TeachRelearnedMove enseña un movimiento recordado en el primer slot vacío (si replaceSlot < 0)
// o sobrescribiendo replaceSlot (0..3), respetando CannotForgetMove (MOs), PP Bonus,
// SummaryMoveRelearnerFullPP y RemoveRelearnerTMFromBag (PBH: MENU_STATE_TRY_OVERWRITE_MOVE /
// MENU_STATE_PRINT_TEXT_THEN_FANFARE en src/move_relearner.c:830-868).
// Devuelve (learned, forgottenMove).
func TeachRelearnedMove(
	boxMon *entity.BoxPokemon,
	move constants.Move,
	replaceSlot int,
	state constants.MoveRelearnerState,
	mode constants.RelearnMode,
	ctx RelearnerContext,
) (bool, constants.Move) {
	if boxMon == nil || move == constants.MoveNone {
		return false, constants.MoveNone
	}

	if replaceSlot < 0 {
		res := entity.GiveMoveToBoxMon(boxMon, ctx.Snap, move)
		learned := res != constants.MonHasMaxMoves && res != constants.MonAlreadyKnowsMove
		if learned {
			RemoveRelearnerTMFromBag(move, state, ctx)
		}
		return learned, constants.MoveNone
	}

	if replaceSlot >= constants.MaxMonMoves {
		return false, constants.MoveNone
	}
	if entity.BoxMonKnowsMove(boxMon, move) {
		return false, constants.MoveNone
	}

	slot := uint8(replaceSlot)
	forgotten := boxMon.Moves[slot]
	if entity.CannotForgetMove(forgotten, ctx.PokeCfg) {
		return false, constants.MoveNone
	}
	originalPP := boxMon.PP[slot]

	entity.RemoveBoxMonPPBonus(boxMon, slot)
	entity.SetBoxMonMoveSlot(boxMon, ctx.Snap, move, slot)
	newPP := boxMon.PP[slot]

	if !ctx.SummaryCfg.SummaryMoveRelearnerFullPP &&
		(mode == constants.RelearnModePSSPageBattleMoves || mode == constants.RelearnModePSSPageContestMoves) &&
		originalPP < newPP {
		boxMon.PP[slot] = originalPP
	}
	RemoveRelearnerTMFromBag(move, state, ctx)
	return true, forgotten
}
