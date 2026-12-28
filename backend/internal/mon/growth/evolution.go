// PBH Ref: include/evolution_scene.h, src/evolution_scene.c
// Nota de portado ([mixto-grafico]): toda la animación de sprites, paletas, partículas, música
// y máquina de estados visual de src/evolution_scene.c pertenece al cliente y se descarta;
// aquí se porta la lógica autoritativa de evolución, aprendizaje de movimientos y generación de Shedinja.
package growth

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const shedinjaJapaneseName = "ヌケニン"

// EvolutionExecContext aporta las dependencias autoritativas necesarias para ejecutar una evolución.
type EvolutionExecContext struct {
	EvoCtx          entity.EvolutionContext
	BattleCfg       config.BattleConfig
	GameLanguage    constants.Language
	OnPokedexUpdate func(natDex constants.NationalDexOrder) // Marca visto + capturado
	OnEvolvedStat   func()                                  // Incrementa GAME_STAT_EVOLVED_POKEMON
}

// EvolutionResult resume el efecto autoritativo de ExecuteEvolution para notificar al cliente.
type EvolutionResult struct {
	Evolved             bool
	Canceled            bool
	PreEvoSpecies       constants.SpeciesID
	PostEvoSpecies      constants.SpeciesID
	ShedinjaSpawned     bool
	ShedinjaSlot        int
	ShedinjaPending     bool // true si hay PendingReplaceMoves y debe llamarse FinalizeEvolution tras resolverlos
	AutoLearnedMoves    []constants.Move
	PendingReplaceMoves []constants.Move
}

// CreateShedinja verifica las evoluciones EVO_SPLIT_FROM_EVO de preEvoSpecies y genera el clon
// (ej. Shedinja al evolucionar Nincada a Ninjask) en el equipo si hay hueco libre (PBH: CreateShedinja).
func CreateShedinja(
	preEvoSpecies constants.SpeciesID,
	postEvoSpecies constants.SpeciesID,
	mon *entity.Pokemon,
	party []entity.Pokemon,
	partyCount *int,
	ctx EvolutionExecContext,
) (bool, int) {
	if mon == nil || ctx.EvoCtx.Snap == nil || partyCount == nil {
		return false, -1
	}

	sp := ctx.EvoCtx.Snap.Species[entity.SanitizeSpeciesID(ctx.EvoCtx.Snap, preEvoSpecies)]
	evolutions := sp.Evolutions
	if len(evolutions) == 0 {
		return false, -1
	}

	spawned := false
	spawnSlot := -1

	shedinjaEvoCtx := ctx.EvoCtx
	shedinjaEvoCtx.PartyID = constants.PartySize
	shedinjaEvoCtx.TradePartner = nil

	for _, evo := range evolutions {
		if uint16(evo.Method) == constants.EvolutionsEnd {
			break
		}
		if evo.Method == constants.EvoSplitFromEvo &&
			constants.SpeciesID(evo.Param) == postEvoSpecies &&
			*partyCount < constants.PartySize &&
			*partyCount < len(party) &&
			entity.DoesMonMeetAdditionalConditions(mon, evo.Params, nil, constants.CheckEvo, shedinjaEvoCtx) {

			slot := *partyCount
			shedinja := &party[slot]
			*shedinja = *mon

			shedinja.Box.SetSpecies(evo.TargetSpecies)
			shedinja.Box.Nickname = entity.GetSpeciesName(ctx.EvoCtx.Snap, evo.TargetSpecies)
			shedinja.Box.HeldItem = constants.ItemNone
			shedinja.Box.Markings = 0

			if ctx.EvoCtx.PokeCfg.ShedinjaBall >= constants.Gen4 {
				shedinja.Box.Pokeball = constants.BallPoke
				if ctx.EvoCtx.RemoveBagItem != nil {
					ctx.EvoCtx.RemoveBagItem(constants.ItemPokeBall, 1)
				}
			}

			// Limpiar cintas de concurso y cintas especiales (PBH: MON_DATA_COOL_RIBBON..MON_DATA_WORLD_RIBBON).
			shedinja.Box.CoolRibbon = 0
			shedinja.Box.BeautyRibbon = 0
			shedinja.Box.CuteRibbon = 0
			shedinja.Box.SmartRibbon = 0
			shedinja.Box.ToughRibbon = 0
			shedinja.Box.ChampionRibbon = false
			shedinja.Box.WinningRibbon = false
			shedinja.Box.VictoryRibbon = false
			shedinja.Box.ArtistRibbon = false
			shedinja.Box.EffortRibbon = false
			shedinja.Box.MarineRibbon = false
			shedinja.Box.LandRibbon = false
			shedinja.Box.SkyRibbon = false
			shedinja.Box.CountryRibbon = false
			shedinja.Box.NationalRibbon = false
			shedinja.Box.EarthRibbon = false
			shedinja.Box.WorldRibbon = false

			shedinja.SetStatus(constants.Status1None)
			shedinja.Mail = constants.MailNone

			entity.CalculateMonStats(shedinja, ctx.EvoCtx.Snap, ctx.BattleCfg)
			*partyCount = slot + 1

			if ctx.OnPokedexUpdate != nil {
				ctx.OnPokedexUpdate(entity.SpeciesToNationalPokedexNum(ctx.EvoCtx.Snap, evo.TargetSpecies))
			}

			if shedinja.Box.EffectiveSpecies() == constants.SpeciesShedinja &&
				shedinja.Box.Language == constants.LanguageJapanese &&
				mon.Box.EffectiveSpecies() == constants.SpeciesNinjask {
				shedinja.Box.Nickname = shedinjaJapaneseName
			}

			spawned = true
			spawnSlot = slot
		}
	}

	return spawned, spawnSlot
}

// ExecuteEvolution aplica la transición autoritativa de evolución de mon a postEvoSpecies,
// respetando cancelación (solo si canStopEvo == true), reseteo de EvolutionTracker, recálculo de stats,
// renombrado automático, actualización de Pokédex, aprendizaje de movimientos de evolución y CreateShedinja
// (PBH: Task_EvolutionScene EVOSTATE_SET_MON_EVOLVED / EVOSTATE_TRY_LEARN_MOVE / EVOSTATE_END).
func ExecuteEvolution(
	mon *entity.Pokemon,
	postEvoSpecies constants.SpeciesID,
	canStopEvo bool,
	canceled bool,
	party []entity.Pokemon,
	partyCount *int,
	ctx EvolutionExecContext,
) EvolutionResult {
	if mon == nil || postEvoSpecies == constants.SpeciesNone {
		return EvolutionResult{}
	}

	preEvoSpecies := mon.Box.EffectiveSpecies()
	res := EvolutionResult{
		PreEvoSpecies:  preEvoSpecies,
		PostEvoSpecies: postEvoSpecies,
		ShedinjaSlot:   -1,
	}

	if canceled && canStopEvo {
		res.Canceled = true
		return res
	}

	// EVOSTATE_SET_MON_EVOLVED
	mon.Box.SetSpecies(postEvoSpecies)
	mon.Box.EvolutionTracker = 0
	entity.CalculateMonStats(mon, ctx.EvoCtx.Snap, ctx.BattleCfg)
	entity.EvolutionRenameMon(mon, preEvoSpecies, postEvoSpecies, ctx.EvoCtx.Snap, ctx.GameLanguage)

	if ctx.OnPokedexUpdate != nil {
		ctx.OnPokedexUpdate(entity.SpeciesToNationalPokedexNum(ctx.EvoCtx.Snap, postEvoSpecies))
	}
	if ctx.OnEvolvedStat != nil {
		ctx.OnEvolvedStat()
	}
	res.Evolved = true

	// EVOSTATE_TRY_LEARN_MOVE
	var iter entity.MoveLearnIterator
	first := true
	for {
		status, moveToLearn := iter.TryLearningNewMoveEvolution(mon, ctx.EvoCtx.Snap, ctx.EvoCtx.PokeCfg, first)
		first = false
		if status == 0 {
			break
		}
		if status == constants.MonAlreadyKnowsMove {
			continue
		}
		if status == constants.MonHasMaxMoves {
			res.PendingReplaceMoves = append(res.PendingReplaceMoves, moveToLearn)
		} else {
			res.AutoLearnedMoves = append(res.AutoLearnedMoves, moveToLearn)
		}
	}

	// EVOSTATE_END: solo crear Shedinja inmediatamente si no hay reemplazos pendientes.
	// Si hay PendingReplaceMoves, el llamador debe resolverlos con ApplyEvolutionMoveReplace
	// y luego invocar FinalizeEvolution para que Shedinja herede los movimientos definitivos (PBH: EVOSTATE_END).
	if len(res.PendingReplaceMoves) == 0 {
		if spawned, slot := CreateShedinja(preEvoSpecies, postEvoSpecies, mon, party, partyCount, ctx); spawned {
			res.ShedinjaSpawned = true
			res.ShedinjaSlot = slot
		}
	} else {
		res.ShedinjaPending = true
	}

	return res
}

// ApplyEvolutionMoveReplace sobrescribe replaceSlot con un movimiento pendiente de evolución,
// validando CannotForgetMove (MOs), limpiando PP Bonus y asignando el nuevo slot
// (PBH: EVOSTATE_REPLACE_MOVE / T_EVOSTATE_REPLACE_MOVE en src/evolution_scene.c).
func ApplyEvolutionMoveReplace(
	mon *entity.Pokemon,
	move constants.Move,
	replaceSlot uint8,
	snap *catalog.CatalogSnapshot,
	pokeCfg config.PokemonConfig,
) (bool, constants.Move) {
	if mon == nil || move == constants.MoveNone || replaceSlot >= constants.MaxMonMoves {
		return false, constants.MoveNone
	}
	if entity.BoxMonKnowsMove(&mon.Box, move) {
		return false, constants.MoveNone
	}
	forgotten := mon.Box.Moves[replaceSlot]
	if entity.CannotForgetMove(forgotten, pokeCfg) {
		return false, constants.MoveNone
	}
	entity.RemoveMonPPBonus(mon, replaceSlot)
	entity.SetMonMoveSlot(mon, snap, move, replaceSlot)
	return true, forgotten
}

// FinalizeEvolution ejecuta EVOSTATE_END tras resolver los PendingReplaceMoves de una evolución normal,
// permitiendo que Shedinja herede los movimientos finales del Pokémon evolucionado (PBH: CreateShedinja en EVOSTATE_END).
func FinalizeEvolution(
	preEvoSpecies constants.SpeciesID,
	postEvoSpecies constants.SpeciesID,
	mon *entity.Pokemon,
	party []entity.Pokemon,
	partyCount *int,
	ctx EvolutionExecContext,
) (bool, int) {
	return CreateShedinja(preEvoSpecies, postEvoSpecies, mon, party, partyCount, ctx)
}

// ExecuteTradeEvolution ejecuta una evolución por intercambio (PBH: Task_TradeEvolutionScene en src/evolution_scene.c:1198-1265):
// nunca es cancelable, soporta tanto Pokémon de equipo como de PC (expandiendo/reempaquetando si es necesario)
// y NO invoca CreateShedinja en T_EVOSTATE_END.
func ExecuteTradeEvolution(
	mon *entity.Pokemon,
	postEvoSpecies constants.SpeciesID,
	ctx EvolutionExecContext,
) EvolutionResult {
	if mon == nil || postEvoSpecies == constants.SpeciesNone {
		return EvolutionResult{}
	}

	preEvoSpecies := mon.Box.EffectiveSpecies()
	res := EvolutionResult{
		PreEvoSpecies:  preEvoSpecies,
		PostEvoSpecies: postEvoSpecies,
		ShedinjaSlot:   -1,
	}

	// T_EVOSTATE_SET_MON_EVOLVED
	mon.Box.SetSpecies(postEvoSpecies)
	mon.Box.SetEvolutionTracker(0)
	entity.CalculateMonStats(mon, ctx.EvoCtx.Snap, ctx.BattleCfg)
	entity.EvolutionRenameMon(mon, preEvoSpecies, postEvoSpecies, ctx.EvoCtx.Snap, ctx.GameLanguage)

	if ctx.OnPokedexUpdate != nil {
		ctx.OnPokedexUpdate(entity.SpeciesToNationalPokedexNum(ctx.EvoCtx.Snap, postEvoSpecies))
	}
	if ctx.OnEvolvedStat != nil {
		ctx.OnEvolvedStat()
	}
	res.Evolved = true

	// T_EVOSTATE_TRY_LEARN_MOVE
	var iter entity.MoveLearnIterator
	first := true
	for {
		status, moveToLearn := iter.TryLearningNewMoveEvolution(mon, ctx.EvoCtx.Snap, ctx.EvoCtx.PokeCfg, first)
		first = false
		if status == 0 {
			break
		}
		if status == constants.MonAlreadyKnowsMove {
			continue
		}
		if status == constants.MonHasMaxMoves {
			res.PendingReplaceMoves = append(res.PendingReplaceMoves, moveToLearn)
		} else {
			res.AutoLearnedMoves = append(res.AutoLearnedMoves, moveToLearn)
		}
	}

	// T_EVOSTATE_END: en intercambio nunca se genera Shedinja.
	return res
}
