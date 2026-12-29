// PBH Ref: src/battle_partner.c, include/battle_partner.h
package ai

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const stevenOTID uint32 = 61226

// FillPartnerParty rellena los slots 3..5 de PlayerParty con el equipo del compañero de combate
// (PBH: FillPartnerParty en src/battle_partner.c:21-176).
// Las ramas de Frontier/TowerRecords/Apprentice quedan desacopladas para P10 vía FrontierPort.
func FillPartnerParty(s *state.BattleState, trainerID constants.TrainerID, difficulty constants.DifficultyLevel) bool {
	if s.PlayerParty == nil || s.Snap == nil {
		return false
	}
	partnerBase := constants.TrainerPartner(uint16(constants.PartnerNone), false)
	if trainerID <= partnerBase || !catalog.IsPartnerTrainerID(trainerID, false) {
		return false
	}

	partnerID := constants.BattlePartnerID(trainerID - partnerBase)
	byDiff, ok := s.Snap.BattlePartners[difficulty]
	if !ok {
		byDiff, ok = s.Snap.BattlePartners[constants.DifficultyNormal]
	}
	if !ok {
		return false
	}
	partner, ok := byDiff[partnerID]
	if !ok {
		return false
	}

	for i := 0; i < constants.MultiPartySize; i++ {
		s.PlayerParty[i+constants.MultiPartySize] = entity.Pokemon{}
	}

	otID := computePartnerOTID(partnerID, partner.TrainerName)
	count := len(partner.Party)
	if int(partner.PartySize) > 0 && int(partner.PartySize) < count {
		count = int(partner.PartySize)
	}
	if count > constants.MultiPartySize {
		count = constants.MultiPartySize
	}

	for i := 0; i < count; i++ {
		pm := partner.Party[i]
		dst := &s.PlayerParty[i+constants.MultiPartySize]
		buildPartnerPokemon(s, dst, pm, otID, partner.TrainerName, partner.Gender)
	}
	return true
}

func computePartnerOTID(partnerID constants.BattlePartnerID, partnerName string) uint32 {
	if partnerID == constants.PartnerSteven {
		return stevenOTID
	}
	var firstPart, secondPart, thirdPart uint32
	for k := 0; k < len(partnerName) && k < 3; k++ {
		b := uint32(partnerName[k])
		switch k {
		case 0:
			firstPart, secondPart, thirdPart = b, b, b
		case 1:
			secondPart, thirdPart = b, b
		case 2:
			thirdPart = b
		}
	}
	return ((firstPart % 72) * 1000) + ((secondPart % 23) * 10) + ((thirdPart % 37) % 65536)
}

func buildPartnerPokemon(s *state.BattleState, dst *entity.Pokemon, pm model.TrainerMon, otID uint32, otName string, otGender constants.TrainerGender) {
	personality := s.RNG.Random32()
	if s.Snap != nil {
		if spInfo, ok := s.Snap.Species[pm.Species]; ok {
			if pm.Gender == constants.TrainerMonMale && spInfo.GenderRatio != uint8(constants.MonGenderless) && spInfo.GenderRatio != uint8(constants.MonFemale) {
				personality = (personality & 0xFFFFFF00) | uint32(spInfo.GenderRatio)
				if personality&0xFF < uint32(spInfo.GenderRatio) {
					personality = (personality & 0xFFFFFF00) | 0xFE
				}
			} else if pm.Gender == constants.TrainerMonFemale && spInfo.GenderRatio != uint8(constants.MonGenderless) && spInfo.GenderRatio != uint8(constants.MonMale) {
				personality &= 0xFFFFFF00
			}
		}
	}
	if pm.Nature < constants.NumNatures {
		// Ajustar personalidad para que coincida con pm.Nature preservando el byte de género cuando aplica
		curNat := uint32(personality % uint32(constants.NumNatures))
		wantNat := uint32(pm.Nature)
		if curNat != wantNat {
			diff := (wantNat + uint32(constants.NumNatures) - curNat) % uint32(constants.NumNatures)
			personality += diff * 256
			for personality%uint32(constants.NumNatures) != wantNat {
				personality += 256
			}
		}
	}

	ctx := entity.CreateContext{
		PlayerName: otName,
		BattleCfg:  s.BattleCfg,
	}
	entity.CreateMon(s.RNG, s.Snap, ctx, dst, pm.Species, pm.Level, personality, entity.OTIDPreset(otID))

	dst.Box.SetShiny(pm.IsShiny)
	dst.Box.HeldItem = pm.HeldItem
	dst.Box.TeraType = pm.TeraType
	dst.Box.GigantamaxFactor = pm.GigantamaxFactor
	dst.Box.DynamaxLevel = pm.DynamaxLevel
	if pm.Friendship != 0 {
		dst.Box.Friendship = pm.Friendship
	}
	if pm.Ball != 0 && pm.Ball < constants.PokeBallCount {
		dst.Box.Pokeball = pm.Ball
	}
	if pm.Nickname != "" {
		dst.Box.Nickname = pm.Nickname
	}
	if otName != "" {
		dst.Box.OTName = otName
	}
	dst.Box.OTGender = constants.Gender(otGender)

	// IVs empaquetados (5 bits por stat en orden HP, Atk, Def, Speed, SpAtk, SpDef)
	if pm.IV != 0 {
		dst.Box.IVs[constants.StatHP] = uint8(pm.IV & 0x1F)
		dst.Box.IVs[constants.StatAtk] = uint8((pm.IV >> 5) & 0x1F)
		dst.Box.IVs[constants.StatDef] = uint8((pm.IV >> 10) & 0x1F)
		dst.Box.IVs[constants.StatSpeed] = uint8((pm.IV >> 15) & 0x1F)
		dst.Box.IVs[constants.StatSpAtk] = uint8((pm.IV >> 20) & 0x1F)
		dst.Box.IVs[constants.StatSpDef] = uint8((pm.IV >> 25) & 0x1F)
	}
	// EVs en orden PBH {hp, atk, def, spatk, spdef, speed}
	dst.Box.EVs[constants.StatHP] = pm.EV[0]
	dst.Box.EVs[constants.StatAtk] = pm.EV[1]
	dst.Box.EVs[constants.StatDef] = pm.EV[2]
	dst.Box.EVs[constants.StatSpAtk] = pm.EV[3]
	dst.Box.EVs[constants.StatSpDef] = pm.EV[4]
	dst.Box.EVs[constants.StatSpeed] = pm.EV[5]

	// Movimientos explícitos del compañero
	hasCustomMoves := false
	for _, mv := range pm.Moves {
		if mv != constants.MoveNone {
			hasCustomMoves = true
			break
		}
	}
	if hasCustomMoves {
		for m := 0; m < constants.MaxMonMoves; m++ {
			dst.Box.Moves[m] = pm.Moves[m]
			if pm.Moves[m] != constants.MoveNone && s.Snap != nil {
				dst.Box.PP[m] = s.Snap.GetMovePP(pm.Moves[m])
			} else {
				dst.Box.PP[m] = 0
			}
		}
	}

	// Habilidad específica si se configuró
	if pm.Ability != constants.AbilityNone && s.Snap != nil {
		spInfo := s.Snap.Species[pm.Species]
		for slot, ab := range spInfo.Abilities {
			if ab == pm.Ability {
				dst.Box.AbilityNum = uint8(slot)
				break
			}
		}
	}

	entity.CalculateMonStats(dst, s.Snap, s.BattleCfg)
}
