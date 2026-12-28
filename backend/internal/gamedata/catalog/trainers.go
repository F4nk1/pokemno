// PBH Ref: include/data.h (líneas 228-352)

package catalog

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// TrainerLookupContext sustituye las globales mutables de PBH (gIsDebugBattle, GetDebugAiTrainer,
// GetTrainerDifficultyLevel, GetBattlePartnerDifficultyLevel) por contexto explícito y thread-safe.
type TrainerLookupContext struct {
	Difficulty        constants.DifficultyLevel
	PartnerDifficulty constants.DifficultyLevel
	IsFRLG            bool
	DebugTrainer      *model.Trainer // Si no es nil, replica gIsDebugBattle == TRUE -> GetDebugAiTrainer()
}

// IsPartnerTrainerID indica si trainerID corresponde al rango de compañeros de combate (PBH: IsPartnerTrainerId).
func IsPartnerTrainerID(trainerID constants.TrainerID, isFRLG bool) bool {
	partnerStart := constants.TrainerPartner(uint16(constants.PartnerNone), isFRLG)
	partnerEnd := constants.TrainerPartner(uint16(constants.PartnerCount), isFRLG)
	return trainerID >= partnerStart && trainerID < partnerEnd
}

// SanitizeTrainerID normaliza IDs especiales y fuera de rango a TRAINER_NONE (PBH: SanitizeTrainerId).
func SanitizeTrainerID(trainerID constants.TrainerID, isFRLG bool) constants.TrainerID {
	switch trainerID {
	case constants.TrainerSecretBase,
		constants.TrainerLinkOpponent,
		constants.TrainerUnionRoom:
		return constants.TrainerNone(isFRLG)
	}

	if trainerID < constants.TrainersCount(isFRLG) || IsPartnerTrainerID(trainerID, isFRLG) {
		return trainerID
	}

	return constants.TrainerNone(isFRLG)
}

func (s *CatalogSnapshot) lookupPartner(partnerID constants.BattlePartnerID, difficulty constants.DifficultyLevel) (model.Trainer, bool) {
	if s == nil {
		return model.Trainer{}, false
	}
	if byID, ok := s.BattlePartners[difficulty]; ok {
		if tr, exists := byID[partnerID]; exists {
			return tr, true
		}
	}
	return model.Trainer{}, false
}

func (s *CatalogSnapshot) lookupTrainer(trainerID constants.TrainerID, difficulty constants.DifficultyLevel) (model.Trainer, bool) {
	if s == nil {
		return model.Trainer{}, false
	}
	if byID, ok := s.Trainers[difficulty]; ok {
		if tr, exists := byID[trainerID]; exists {
			return tr, true
		}
	}
	return model.Trainer{}, false
}

// GetTrainerStructFromID devuelve la estructura Trainer correspondiente a trainerID (PBH: GetTrainerStructFromId).
func (s *CatalogSnapshot) GetTrainerStructFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) (model.Trainer, bool) {
	if ctx.DebugTrainer != nil {
		return *ctx.DebugTrainer, true
	}

	sanitizedID := SanitizeTrainerID(trainerID, ctx.IsFRLG)
	if IsPartnerTrainerID(trainerID, ctx.IsFRLG) {
		partnerBase := constants.TrainerPartner(uint16(constants.PartnerNone), ctx.IsFRLG)
		partnerID := constants.BattlePartnerID(sanitizedID - partnerBase)
		return s.lookupPartner(partnerID, ctx.Difficulty)
	}
	return s.lookupTrainer(sanitizedID, ctx.Difficulty)
}

func (s *CatalogSnapshot) isStrictPartnerOverride(trainerID constants.TrainerID, isFRLG bool) (constants.BattlePartnerID, bool) {
	partnerBase := constants.TrainerPartner(uint16(constants.PartnerNone), isFRLG)
	if trainerID > partnerBase && IsPartnerTrainerID(trainerID, isFRLG) {
		return constants.BattlePartnerID(trainerID - partnerBase), true
	}
	return constants.PartnerNone, false
}

// GetTrainerClassFromID devuelve la clase del entrenador (PBH: GetTrainerClassFromId).
func (s *CatalogSnapshot) GetTrainerClassFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) constants.TrainerClassID {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.TrainerClass
}

// GetTrainerClassNameFromID devuelve el nombre de la clase del entrenador (PBH: GetTrainerClassNameFromId).
func (s *CatalogSnapshot) GetTrainerClassNameFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) string {
	if s == nil {
		return ""
	}
	if partnerID, ok := s.isStrictPartnerOverride(trainerID, ctx.IsFRLG); ok {
		tr, _ := s.lookupPartner(partnerID, ctx.PartnerDifficulty)
		return s.TrainerClasses[tr.TrainerClass].Name
	}
	return s.TrainerClasses[s.GetTrainerClassFromID(trainerID, ctx)].Name
}

// GetTrainerNameFromID devuelve el nombre del entrenador o compañero (PBH: GetTrainerNameFromId).
func (s *CatalogSnapshot) GetTrainerNameFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) string {
	if partnerID, ok := s.isStrictPartnerOverride(trainerID, ctx.IsFRLG); ok {
		tr, _ := s.lookupPartner(partnerID, ctx.PartnerDifficulty)
		return tr.TrainerName
	}
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.TrainerName
}

// GetTrainerPicFromID devuelve el sprite frontal del entrenador o compañero (PBH: GetTrainerPicFromId).
func (s *CatalogSnapshot) GetTrainerPicFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) constants.TrainerPicID {
	if partnerID, ok := s.isStrictPartnerOverride(trainerID, ctx.IsFRLG); ok {
		tr, _ := s.lookupPartner(partnerID, ctx.PartnerDifficulty)
		return tr.TrainerPic
	}
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.TrainerPic
}

// GetTrainerBackPicFromID devuelve el sprite trasero del entrenador o compañero (PBH: GetTrainerBackPicFromId).
func (s *CatalogSnapshot) GetTrainerBackPicFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) constants.TrainerPicID {
	if partnerID, ok := s.isStrictPartnerOverride(trainerID, ctx.IsFRLG); ok {
		tr, _ := s.lookupPartner(partnerID, ctx.PartnerDifficulty)
		return tr.TrainerBackPic
	}
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.TrainerBackPic
}

// GetTrainerStartingStatusFromID devuelve los estados iniciales de campo del entrenador (PBH: GetTrainerStartingStatusFromId).
func (s *CatalogSnapshot) GetTrainerStartingStatusFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) model.StartingStatuses {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.StartingStatus
}

// GetTrainerBattleType devuelve el formato de combate del entrenador (PBH: GetTrainerBattleType).
func (s *CatalogSnapshot) GetTrainerBattleType(trainerID constants.TrainerID, ctx TrainerLookupContext) model.TrainerBattleType {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.BattleType
}

// GetTrainerPartySizeFromID devuelve el tamaño del equipo del entrenador (PBH: GetTrainerPartySizeFromId).
func (s *CatalogSnapshot) GetTrainerPartySizeFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) uint8 {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	if tr.PartySize == 0 && len(tr.Party) > 0 {
		return uint8(len(tr.Party))
	}
	return tr.PartySize
}

// DoesTrainerHaveMugshot informa si el entrenador tiene mugshot configurado (PBH: DoesTrainerHaveMugshot).
func (s *CatalogSnapshot) DoesTrainerHaveMugshot(trainerID constants.TrainerID, ctx TrainerLookupContext) bool {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.MugshotColor != 0
}

// GetTrainerMugshotColorFromID devuelve el color de mugshot del entrenador (PBH: GetTrainerMugshotColorFromId).
func (s *CatalogSnapshot) GetTrainerMugshotColorFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) uint8 {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.MugshotColor
}

// GetTrainerItemsFromID devuelve los objetos de batalla del entrenador (PBH: GetTrainerItemsFromId).
func (s *CatalogSnapshot) GetTrainerItemsFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) [model.MaxTrainerItems]constants.Item {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.Items
}

// GetTrainerPartyFromID devuelve el equipo Pokémon del entrenador (PBH: GetTrainerPartyFromId).
func (s *CatalogSnapshot) GetTrainerPartyFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) []model.TrainerMon {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.Party
}

// GetTrainerAIFlagsFromID devuelve los flags de IA del entrenador (PBH: GetTrainerAIFlagsFromId).
func (s *CatalogSnapshot) GetTrainerAIFlagsFromID(trainerID constants.TrainerID, ctx TrainerLookupContext) constants.AIFlag {
	tr, _ := s.GetTrainerStructFromID(trainerID, ctx)
	return tr.AIFlags
}
