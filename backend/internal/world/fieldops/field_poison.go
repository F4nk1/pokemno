// PBH Ref: src/field_poison.c, include/field_poison.h
// --- cuidado revisar por ser implementacion de IA
package fieldops

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// FieldPoisonWhiteOutOutcome recoge el resultado completo de TryFieldPoisonWhiteOut:
// la lista de slots que se debilitaron o sobrevivieron al veneno en esta comprobación
// y el código de whiteout resultante (PBH: Task_TryFieldPoisonWhiteOut).
type FieldPoisonWhiteOutOutcome struct {
	Result         constants.FieldPoisonWhiteout
	AffectedSlots  []int
	ShouldFlashMap bool
}

func isMonValidSpecies(mon *entity.Pokemon) bool {
	if mon == nil {
		return false
	}
	species := mon.Box.SpeciesOrEgg()
	return species != constants.SpeciesNone && species != constants.SpeciesEgg
}

// AllMonsFainted devuelve true si ningún Pokémon válido del equipo tiene PS > 0 (PBH: AllMonsFainted).
func AllMonsFainted(party []entity.Pokemon) bool {
	limit := len(party)
	if limit > constants.PartySize {
		limit = constants.PartySize
	}
	for i := 0; i < limit; i++ {
		if isMonValidSpecies(&party[i]) && party[i].HP != 0 {
			return false
		}
	}
	return true
}

// MonFaintedFromPoison comprueba si el Pokémon en party[idx] alcanzó el umbral de debilitamiento/cura
// por veneno en el overworld (PS == 0 en Gen < 4; PS == 1 en Gen >= 4) (PBH: MonFaintedFromPoison).
func MonFaintedFromPoison(party []entity.Pokemon, idx int, owCfg config.OverworldConfig) bool {
	if idx < 0 || idx >= len(party) {
		return false
	}
	mon := &party[idx]
	targetHP := uint16(1)
	if owCfg.PoisonDamage < constants.Gen4 {
		targetHP = 0
	}
	return isMonValidSpecies(mon) &&
		mon.HP == targetHP &&
		storage.GetAilmentFromStatus(mon.Status) == constants.AilmentPSN
}

func faintFromFieldPoison(
	mon *entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	owCfg config.OverworldConfig,
	friendshipCtx entity.FriendshipContext,
	r *rng.RNG,
) {
	if mon == nil {
		return
	}
	if owCfg.PoisonDamage < constants.Gen4 {
		entity.AdjustFriendship(r, mon, constants.FriendshipEventFaintFieldPsn, snap, friendshipCtx)
	}
	mon.Status = constants.Status1None
}

// TryFieldPoisonWhiteOut procesa los debilitamientos/curaciones por veneno del equipo,
// actualiza ws.SpecialVarResult con FldPsnNoWhiteout / FldPsnWhiteout / FldPsnFrontierWhiteout
// y devuelve el resumen completo (PBH: TryFieldPoisonWhiteOut / Task_TryFieldPoisonWhiteOut).
func TryFieldPoisonWhiteOut(
	party []entity.Pokemon,
	ws *state.WorldState,
	snap *catalog.CatalogSnapshot,
	owCfg config.OverworldConfig,
	frontier state.FrontierWorldPort,
	friendshipCtx entity.FriendshipContext,
	r *rng.RNG,
) FieldPoisonWhiteOutOutcome {
	var out FieldPoisonWhiteOutOutcome
	limit := len(party)
	if limit > constants.PartySize {
		limit = constants.PartySize
	}
	for i := 0; i < limit; i++ {
		if MonFaintedFromPoison(party, i, owCfg) {
			faintFromFieldPoison(&party[i], snap, owCfg, friendshipCtx, r)
			out.AffectedSlots = append(out.AffectedSlots, i)
		}
	}

	if AllMonsFainted(party) {
		inFacility := frontier != nil && (frontier.InBattlePyramid() || frontier.InBattlePike() || frontier.IsTrainerHillActive())
		if inFacility {
			out.Result = constants.FldPsnFrontierWhiteout
		} else {
			out.Result = constants.FldPsnWhiteout
		}
	} else {
		out.Result = constants.FldPsnNoWhiteout
	}

	if ws != nil {
		ws.SpecialVarResult = uint16(out.Result)
	}
	return out
}

// DoPoisonFieldEffect aplica 1 PS de daño por veneno a cada Pokémon envenenado del equipo
// al caminar en el overworld, respetando OW_POISON_DAMAGE (< GEN_4 debilita y ejecuta TryFormChange(FormChangeFaint);
// >= GEN_4 detiene el daño en 1 PS para curar el veneno) (PBH: DoPoisonFieldEffect).
func DoPoisonFieldEffect(
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	owCfg config.OverworldConfig,
	battleCfg config.BattleConfig,
	formEnv entity.FormChangeEnv,
) (constants.FieldPoisonResult, bool) {
	limit := len(party)
	if limit > constants.PartySize {
		limit = constants.PartySize
	}
	var numPoisoned uint32
	var numFainted uint32

	for i := 0; i < limit; i++ {
		mon := &party[i]
		if mon.Box.HasSpecies && storage.GetAilmentFromStatus(mon.Status) == constants.AilmentPSN {
			hp := mon.HP
			if owCfg.PoisonDamage < constants.Gen4 {
				if hp == 0 {
					entity.TryFormChange(mon, snap, battleCfg, constants.FormChangeFaint, constants.ItemNone, 0, constants.SpeciesNone, formEnv)
					numFainted++
				} else {
					hp--
					if hp == 0 {
						entity.TryFormChange(mon, snap, battleCfg, constants.FormChangeFaint, constants.ItemNone, 0, constants.SpeciesNone, formEnv)
						numFainted++
					}
				}
			} else {
				if hp == 1 {
					numFainted++
				} else {
					if hp > 0 {
						hp--
					}
					if hp == 1 {
						numFainted++
					}
				}
			}
			mon.HP = hp
			numPoisoned++
		}
	}

	shouldFlash := numFainted != 0 || numPoisoned != 0
	if numFainted != 0 {
		return constants.FldPsnFnt, shouldFlash
	}
	if numPoisoned != 0 {
		return constants.FldPsnPsn, shouldFlash
	}
	return constants.FldPsnNone, false
}
