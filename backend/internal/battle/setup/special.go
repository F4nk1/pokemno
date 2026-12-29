// PBH Ref: src/battle_special.c, include/battle_special.h
// Lógica de servidor para combates especiales de entrenador (Base Secreta y Multi in-game).
// Nota de portado: el subsistema físico Nintendo e-Reader de GBA (SPECIAL_BATTLE_EREADER,
// BattleTowerEReaderTrainer, ValidateEReaderTrainer, CopyEReaderTrainerGreeting/Farewell)
// queda descartado explícitamente por ser hardware exclusivo de GBA sin uso en el servidor MMO.
package setup

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const specialBattleSkipRestore uint8 = 0xFF

// SpecialBattleBackup guarda el respaldo de objetos equipados (Base Secreta) o equipo original (Multi)
// para restaurarlo al finalizar el combate especial (PBH: gSaveBlock1Ptr->playerParty en src/battle_special.c).
type SpecialBattleBackup struct {
	HeldItems        [constants.PartySize]constants.Item
	SavedPlayerParty [constants.PartySize]entity.Pokemon
	Active           bool
}

// SetupSpecialTrainerBattle prepara un combate especial de entrenador (Base Secreta o Multi)
// replicando la lógica de servidor de DoSpecialTrainerBattle en src/battle_special.c:66-123.
func SetupSpecialTrainerBattle(
	bs *BattleSession,
	specialType constants.SpecialBattle,
	multiType constants.MultiBattleType,
	partnerID constants.BattlePartnerID,
	trainerA, trainerB constants.TrainerID,
	playerActor state.Actor,
) SpecialBattleBackup {
	var backup SpecialBattleBackup
	if bs == nil || bs.State == nil {
		return backup
	}
	s := bs.State
	s.Scripting.SpecialTrainerBattleType = uint8(specialType)

	switch specialType {
	case constants.SpecialBattleSecretBase:
		if s.PlayerParty != nil {
			for i := 0; i < constants.PartySize; i++ {
				backup.HeldItems[i] = s.PlayerParty[i].Box.HeldItem
			}
			backup.Active = true
		}
		s.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeSecretBase
		s.Trainer.OpponentA = constants.TrainerSecretBase
		bs.ConfigureTrainerBattle(constants.TrainerSecretBase, playerActor)
		// Preservar BattleTypeSecretBase y SpecialTrainerBattleType tras ConfigureTrainerBattle
		s.BattleTypeFlags |= constants.BattleTypeSecretBase
		s.Scripting.SpecialTrainerBattleType = uint8(constants.SpecialBattleSecretBase)

	case constants.SpecialBattleMulti:
		if s.PlayerParty != nil {
			backup.SavedPlayerParty = *s.PlayerParty
			backup.Active = true
		}
		bs.ConfigureMultiBattle(multiType, partnerID, trainerA, trainerB, playerActor)
		if multiType&constants.MultiBattleChooseMons != 0 {
			// PBH: Skip mons restoring (done in caller script)
			s.Scripting.SpecialTrainerBattleType = specialBattleSkipRestore
		}

	case constants.SpecialBattleEReader:
		// Hardware e-Reader de GBA descartado en backend MMO (no-op intencional).
	}

	return backup
}

// HandleSpecialTrainerBattleEnd aplica la restauración post-combate correspondiente al tipo especial
// y guarda el resultado en recordedSession si existe
// (PBH: HandleSpecialTrainerBattleEnd en src/battle_special.c:28-55).
func HandleSpecialTrainerBattleEnd(
	s *state.BattleState,
	backup *SpecialBattleBackup,
	recordedSession *RecordedBattleSession,
) {
	if s == nil {
		return
	}
	if recordedSession != nil {
		recordedSession.SaveBattleOutcome(s.BattleOutcome)
	}
	if backup == nil || !backup.Active || s.PlayerParty == nil {
		return
	}

	switch constants.SpecialBattle(s.Scripting.SpecialTrainerBattleType) {
	case constants.SpecialBattleSecretBase:
		for i := 0; i < constants.PartySize; i++ {
			s.PlayerParty[i].Box.HeldItem = backup.HeldItems[i]
		}
	case constants.SpecialBattleMulti:
		for i := 0; i < constants.MultiPartySize; i++ {
			if s.PlayerParty[i].Box.EffectiveSpecies() != constants.SpeciesNone {
				backup.SavedPlayerParty[i] = s.PlayerParty[i]
			}
		}
		*s.PlayerParty = backup.SavedPlayerParty
	}
}
