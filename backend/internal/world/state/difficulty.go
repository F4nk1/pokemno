// PBH Ref: src/difficulty.c, include/difficulty.h
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
)

// GetCurrentDifficultyLevel devuelve el nivel de dificultad activo según B_VAR_DIFFICULTY
// (PBH: GetCurrentDifficultyLevel). Si VarDifficulty es 0 devuelve DifficultyNormal.
func (w *WorldState) GetCurrentDifficultyLevel(battleCfg config.BattleConfig) constants.DifficultyLevel {
	if battleCfg.VarDifficulty == 0 {
		return constants.DifficultyNormal
	}
	return constants.DifficultyLevel(w.VarGet(battleCfg.VarDifficulty))
}

// SetCurrentDifficultyLevel asigna la dificultad deseada (con tope en DifficultyMax)
// en B_VAR_DIFFICULTY (PBH: SetCurrentDifficultyLevel).
func (w *WorldState) SetCurrentDifficultyLevel(battleCfg config.BattleConfig, desiredDifficulty constants.DifficultyLevel) {
	if battleCfg.VarDifficulty == 0 {
		return
	}
	if desiredDifficulty > constants.DifficultyMax {
		desiredDifficulty = constants.DifficultyMax
	}
	w.VarSet(battleCfg.VarDifficulty, uint16(desiredDifficulty))
}

// GetBattlePartnerDifficultyLevel resuelve la dificultad aplicable para un compañero de combate
// (PBH: GetBattlePartnerDifficultyLevel). Si la dificultad activa no tiene equipo definido para
// ese compañero, recurre a DifficultyNormal.
func (w *WorldState) GetBattlePartnerDifficultyLevel(snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig, partnerID uint16) constants.DifficultyLevel {
	difficulty := w.GetCurrentDifficultyLevel(battleCfg)

	partnerOffset := uint16(constants.TrainerPartner(uint16(constants.PartnerNone), false))
	if partnerID > partnerOffset {
		partnerID -= partnerOffset
	}

	if difficulty == constants.DifficultyNormal {
		return constants.DifficultyNormal
	}
	if snap == nil {
		return constants.DifficultyNormal
	}
	partnersForDiff := snap.BattlePartners[difficulty]
	partner, ok := partnersForDiff[constants.BattlePartnerID(partnerID)]
	if !ok || len(partner.Party) == 0 {
		return constants.DifficultyNormal
	}
	return difficulty
}

// GetTrainerDifficultyLevel resuelve la dificultad aplicable para un entrenador
// (PBH: GetTrainerDifficultyLevel). Si la dificultad activa no tiene equipo definido para
// ese entrenador, recurre a DifficultyNormal.
func (w *WorldState) GetTrainerDifficultyLevel(snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig, trainerID constants.TrainerID) constants.DifficultyLevel {
	difficulty := w.GetCurrentDifficultyLevel(battleCfg)
	if difficulty == constants.DifficultyNormal {
		return constants.DifficultyNormal
	}
	if snap == nil {
		return constants.DifficultyNormal
	}
	trainersForDiff := snap.Trainers[difficulty]
	trainer, ok := trainersForDiff[trainerID]
	if !ok || len(trainer.Party) == 0 {
		return constants.DifficultyNormal
	}
	return difficulty
}

// ScriptIncreaseDifficulty incrementa la dificultad en 1 si aún no supera DifficultyMax
// (PBH: Script_IncreaseDifficulty). Devuelve true si se modificó la variable.
func (w *WorldState) ScriptIncreaseDifficulty(battleCfg config.BattleConfig) bool {
	if battleCfg.VarDifficulty == 0 {
		return false
	}
	currentDifficulty := w.GetCurrentDifficultyLevel(battleCfg)
	currentDifficulty++
	if currentDifficulty > constants.DifficultyMax {
		return false
	}
	w.SetCurrentDifficultyLevel(battleCfg, currentDifficulty)
	return true
}

// ScriptDecreaseDifficulty reduce la dificultad en 1 si es mayor que 0
// (PBH: Script_DecreaseDifficulty). Devuelve true si se modificó la variable.
func (w *WorldState) ScriptDecreaseDifficulty(battleCfg config.BattleConfig) bool {
	if battleCfg.VarDifficulty == 0 {
		return false
	}
	currentDifficulty := w.GetCurrentDifficultyLevel(battleCfg)
	if currentDifficulty == 0 {
		return false
	}
	currentDifficulty--
	w.SetCurrentDifficultyLevel(battleCfg, currentDifficulty)
	return true
}

// ScriptGetDifficulty almacena la dificultad actual en VarResult y la devuelve (PBH: Script_GetDifficulty).
func (w *WorldState) ScriptGetDifficulty(battleCfg config.BattleConfig) constants.DifficultyLevel {
	diff := w.GetCurrentDifficultyLevel(battleCfg)
	w.SpecialVarResult = uint16(diff)
	return diff
}

// ScriptSetDifficulty establece la dificultad desde un comando de script (PBH: Script_SetDifficulty).
func (w *WorldState) ScriptSetDifficulty(battleCfg config.BattleConfig, desiredDifficulty constants.DifficultyLevel) {
	w.SetCurrentDifficultyLevel(battleCfg, desiredDifficulty)
}
