// PBH Ref: include/chooseboxmon.h, src/chooseboxmon.c
// Nota de portado ([mixto-grafico]): la selección visual de cajas y la máquina de estados
// UI de LearnMove pertenecen al cliente y se descartan; aquí se portan los 6 filtros autoritativos
// de elegibilidad de BoxPokemon (Normal, Trade, Daycare, MoveTutor, MoveDeleter, MoveRelearner).
package storage

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/growth"
)

// Constantes de resultado de filtrado de BoxPokemon (PBH: VALID_MON / INVALID_MON en src/chooseboxmon.c).
const (
	ValidMon   uint32 = 0
	InvalidMon uint32 = 1
)

// BoxMonFilterContext aporta los parámetros de filtro que en PBH residen en gSpecialVar_0x8009,
// gSpecialVar_0x8005 y gMoveRelearnerState.
type BoxMonFilterContext struct {
	Snap               *catalog.CatalogSnapshot
	RequiredSpecies    constants.SpeciesID          // SelectPCMonTrade (PBH: gSpecialVar_0x8009)
	MoveToLearn        constants.Move               // SelectPCMonMoveTutor (PBH: gSpecialVar_0x8005)
	MoveRelearnerState constants.MoveRelearnerState // SelectPCMonMoveRelearner
	RelearnerCtx       growth.RelearnerContext
}

// IsStrictSelectionType indica si selectionType bloquea la selección de Pokémon excluidos (PBH: isStrict).
func IsStrictSelectionType(selectionType constants.PCMonSelectionType) bool {
	return selectionType == constants.SelectPCMonDaycare
}

// IsBoxMonExcluded evalúa el filtro correspondiente a selectionType (PBH: IsBoxMonExcluded).
// Devuelve ValidMon (0) si es válido o un código distinto de 0 (InvalidMon o CanMoveBeLearned).
func IsBoxMonExcluded(boxMon *entity.BoxPokemon, selectionType constants.PCMonSelectionType, ctx BoxMonFilterContext) uint32 {
	if boxMon == nil {
		return InvalidMon
	}

	switch selectionType {
	case constants.SelectPCMonNormal:
		return ValidMon

	case constants.SelectPCMonTrade:
		if boxMon.SpeciesOrEgg() == ctx.RequiredSpecies {
			return ValidMon
		}
		return InvalidMon

	case constants.SelectPCMonDaycare:
		if boxMon.IsEggOrBadEgg() {
			return InvalidMon
		}
		return ValidMon

	case constants.SelectPCMonMoveTutor:
		if boxMon.IsEggOrBadEgg() {
			return uint32(constants.CannotLearnMoveIsEgg)
		}
		if entity.BoxMonKnowsMove(boxMon, ctx.MoveToLearn) {
			return uint32(constants.AlreadyKnowsMove)
		}
		if entity.CanLearnTeachableMove(ctx.Snap, boxMon.EffectiveSpecies(), ctx.MoveToLearn) {
			return ValidMon
		}
		return uint32(constants.CannotLearnMove)

	case constants.SelectPCMonMoveDeleter:
		if boxMon.IsEggOrBadEgg() {
			return InvalidMon
		}
		if boxMon.Moves[1] == constants.MoveNone { // Solo conoce un movimiento
			return InvalidMon
		}
		return ValidMon

	case constants.SelectPCMonMoveRelearner:
		if boxMon.IsEggOrBadEgg() {
			return InvalidMon
		}
		if growth.CanBoxMonRelearnMoves(boxMon, ctx.MoveRelearnerState, ctx.RelearnerCtx) {
			return ValidMon
		}
		return InvalidMon

	default:
		return InvalidMon
	}
}

// CanBoxMonBeSelected indica si boxMon puede ser elegido en el selector según isStrict (PBH: CanBoxMonBeSelected).
func CanBoxMonBeSelected(boxMon *entity.BoxPokemon, selectionType constants.PCMonSelectionType, ctx BoxMonFilterContext) bool {
	if !IsStrictSelectionType(selectionType) {
		return true
	}
	return IsBoxMonExcluded(boxMon, selectionType, ctx) == ValidMon
}

// BoxMoveLearnResult resume el resultado autoritativo de enseñar un movimiento a un BoxPokemon
// (PBH: LearnMove en src/chooseboxmon.c:167-314).
type BoxMoveLearnResult struct {
	Eligibility   uint32 // ValidMon (0) o código CanMoveBeLearned
	Learned       bool
	NeedsReplace  bool
	ForgottenMove constants.Move
}

// LearnBoxMonMove implementa el flujo autoritativo de LearnMove sobre un BoxPokemon (de equipo o caja):
// valida elegibilidad (huevo/enseñable/ya conocido), inserta en hueco libre si replaceSlot < 0 o
// reemplaza replaceSlot (0..3) respetando CannotForgetMove, RemoveBoxMonPPBonus y SetBoxMonMoveSlot
// (PBH: LearnMove en src/chooseboxmon.c:167-314).
func LearnBoxMonMove(
	boxMon *entity.BoxPokemon,
	move constants.Move,
	replaceSlot int,
	snap *catalog.CatalogSnapshot,
	pokeCfg config.PokemonConfig,
) BoxMoveLearnResult {
	elig := IsBoxMonExcluded(boxMon, constants.SelectPCMonMoveTutor, BoxMonFilterContext{
		Snap:        snap,
		MoveToLearn: move,
	})
	if elig != ValidMon {
		return BoxMoveLearnResult{Eligibility: elig}
	}

	if replaceSlot < 0 {
		res := entity.GiveMoveToBoxMon(boxMon, snap, move)
		if res == constants.MonHasMaxMoves {
			return BoxMoveLearnResult{Eligibility: ValidMon, NeedsReplace: true}
		}
		return BoxMoveLearnResult{Eligibility: ValidMon, Learned: res != constants.MonAlreadyKnowsMove}
	}

	if replaceSlot >= constants.MaxMonMoves {
		return BoxMoveLearnResult{Eligibility: ValidMon}
	}
	slot := uint8(replaceSlot)
	forgotten := boxMon.Moves[slot]
	if entity.CannotForgetMove(forgotten, pokeCfg) {
		return BoxMoveLearnResult{Eligibility: ValidMon}
	}
	entity.RemoveBoxMonPPBonus(boxMon, slot)
	entity.SetBoxMonMoveSlot(boxMon, snap, move, slot)
	return BoxMoveLearnResult{
		Eligibility:   ValidMon,
		Learned:       true,
		ForgottenMove: forgotten,
	}
}
