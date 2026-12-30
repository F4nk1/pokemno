// PBH Ref: include/battle_frontier.h, src/battle_frontier.c
// Orquestación de combates en instalaciones del Frente Batalla, generación de Pokémon
// (CreateFacilityMon), armado de equipos de entrenadores/amigos/aprendices/Ases y
// contador de combates (battlesCount % 20 == 0 -> UpdateGymLeaderRematch).
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/fieldops"
)

const (
	// TrainerRecordMixingFriend es el primer ID reservado para amigos de mezcla de récords (PBH: TRAINER_RECORD_MIXING_FRIEND = 300).
	TrainerRecordMixingFriend uint16 = 300
	// TrainerRecordMixingApprentice es el primer ID reservado para aprendices (PBH: TRAINER_RECORD_MIXING_APPRENTICE = 400).
	TrainerRecordMixingApprentice uint16 = 400
	// TrainerEReader es el ID reservado del entrenador e-Reader (PBH: TRAINER_EREADER = 500).
	TrainerEReader uint16 = 500
	// FrontierTrainersCount es el número de entrenadores estándar del Frente Batalla (300).
	FrontierTrainersCount uint16 = 300
)

// HandleFacilityTrainerBattleEnd actualiza battlesCount al finalizar un combate de instalación
// y cada 20 combates dispara UpdateGymLeaderRematch (PBH: HandleFacilityTrainerBattleEnd en src/battle_frontier.c:32-62).
func (m *FrontierManager) HandleFacilityTrainerBattleEnd() {
	if m == nil || m.State == nil {
		return
	}
	switch m.State.SpecialTrainerBattleType {
	case constants.FacilityBattleTower,
		constants.FacilityBattleDome,
		constants.FacilityBattlePalace,
		constants.FacilityBattleArena,
		constants.FacilityBattleFactory,
		constants.FacilityBattlePikeSingle,
		constants.FacilityBattlePikeDouble,
		constants.FacilityBattlePyramid:
		if m.State.BattlesCount < 0xFFFFFF {
			m.State.BattlesCount++
			if m.State.BattlesCount%20 == 0 && m.Session != nil {
				fieldops.UpdateGymLeaderRematch(m.Rematches, m.Session.State, m.Session.RNG)
			}
		} else {
			m.State.BattlesCount = 0xFFFFFF
		}
	case constants.FacilityBattleTrainerHill:
	default:
	}
}

// DoFacilityTrainerBattle configura gBattleTypeFlags y rellena el equipo enemigo correspondiente
// a cada instalación del Frente Batalla (PBH: DoFacilityTrainerBattleInternal en src/battle_frontier.c:74-172).
func (m *FrontierManager) DoFacilityTrainerBattle(facility constants.FacilityBattle) constants.BattleType {
	if m == nil || m.State == nil {
		return 0
	}
	m.State.SpecialTrainerBattleType = facility

	var battleMode constants.FrontierMode
	if m.Session != nil && m.Session.State != nil {
		battleMode = constants.FrontierMode(m.Session.State.VarGet(constants.VarFrontierBattleMode))
	}

	switch facility {
	case constants.FacilityBattleTower:
		flags := constants.BattleTypeTrainer | constants.BattleTypeBattleTower
		switch battleMode {
		case constants.FrontierModeSingles:
			m.FillFrontierTrainerParty(constants.FrontierPartySize)
		case constants.FrontierModeDoubles:
			m.FillFrontierTrainerParty(constants.FrontierDoublesPartySize)
			flags |= constants.BattleTypeDouble
		case constants.FrontierModeMultis:
			m.FillFrontierTrainersParties(constants.FrontierMultiPartySize)
			m.State.PartnerTrainerID = m.State.TrainerIDs[17]
			flags |= constants.BattleTypeDouble | constants.BattleTypeIngamePartner | constants.BattleTypeMulti | constants.BattleTypeTwoOpponents
		case constants.FrontierModeLinkMultis:
			flags |= constants.BattleTypeDouble | constants.BattleTypeLink | constants.BattleTypeMulti | constants.BattleTypeTowerLinkMulti
			m.FillFrontierTrainersParties(constants.FrontierMultiPartySize)
		}
		m.State.BattleTypeFlags = flags

	case constants.FacilityBattleDome:
		flags := constants.BattleTypeTrainer | constants.BattleTypeDome
		if battleMode == constants.FrontierModeDoubles {
			flags |= constants.BattleTypeDouble
		}
		if m.State.OpponentA == uint16(constants.TrainerFrontierBrain) {
			m.FillFrontierTrainerParty(constants.DomeBattlePartySize)
		}
		m.State.BattleTypeFlags = flags

	case constants.FacilityBattlePalace:
		flags := constants.BattleTypeTrainer | constants.BattleTypePalace
		if battleMode == constants.FrontierModeDoubles {
			flags |= constants.BattleTypeDouble
		}
		if m.State.LvlMode != constants.FrontierLvlTent {
			m.FillFrontierTrainerParty(constants.FrontierPartySize)
		} else {
			m.FillTentTrainerParty(constants.FrontierPartySize)
		}
		m.State.BattleTypeFlags = flags

	case constants.FacilityBattleArena:
		flags := constants.BattleTypeTrainer | constants.BattleTypeArena
		if m.State.LvlMode != constants.FrontierLvlTent {
			m.FillFrontierTrainerParty(constants.FrontierPartySize)
		} else {
			m.FillTentTrainerParty(constants.FrontierPartySize)
		}
		m.State.BattleTypeFlags = flags

	case constants.FacilityBattleFactory:
		flags := constants.BattleTypeTrainer | constants.BattleTypeFactory
		if battleMode == constants.FrontierModeDoubles {
			flags |= constants.BattleTypeDouble
		}
		m.FillFactoryTrainerParty()
		m.State.BattleTypeFlags = flags

	case constants.FacilityBattlePikeSingle:
		m.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeBattleTower
		m.FillFrontierTrainerParty(constants.FrontierPartySize)

	case constants.FacilityBattlePikeDouble:
		m.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeBattleTower | constants.BattleTypeDouble | constants.BattleTypeTwoOpponents
		m.FillFrontierTrainersParties(1)

	case constants.FacilityBattlePyramid:
		m.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypePyramid
		m.FillFrontierTrainerParty(constants.FrontierPartySize)

	case constants.FacilityBattleTrainerHill:
		m.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeTrainerHill
	}

	return m.State.BattleTypeFlags
}

// FillFrontierTrainerParty limpia el equipo enemigo y rellena monsCount Pokémon para OpponentA
// (PBH: FillFrontierTrainerParty en src/battle_frontier.c:188-192).
func (m *FrontierManager) FillFrontierTrainerParty(monsCount uint8) {
	if m == nil || m.EnemyParty == nil || m.State == nil {
		return
	}
	m.EnemyParty.Zero()
	m.fillTrainerParty(m.State.OpponentA, 0, monsCount)
}

// FillFrontierTrainersParties limpia el equipo enemigo y rellena equipos para OpponentA (slots 0..)
// y OpponentB (slots 3..) en combates Multi/Dobles de 2 rivales
// (PBH: FillFrontierTrainersParties en src/battle_frontier.c:194-199).
func (m *FrontierManager) FillFrontierTrainersParties(monsCount uint8) {
	if m == nil || m.EnemyParty == nil || m.State == nil {
		return
	}
	m.EnemyParty.Zero()
	m.fillTrainerParty(m.State.OpponentA, 0, monsCount)
	m.fillTrainerParty(m.State.OpponentB, 3, monsCount)
}

func (m *FrontierManager) fillTrainerParty(trainerID uint16, firstMonID, monCount uint8) {
	if m == nil || m.State == nil || m.EnemyParty == nil {
		return
	}
	level := m.SetFacilityPtrsGetLevel()

	if trainerID == TrainerEReader {
		for i := uint8(0); i < constants.FrontierPartySize && int(firstMonID+i) < constants.PartySize; i++ {
			m.CreateBattleTowerMon(&m.EnemyParty.Mons[firstMonID+i], &m.State.EReaderTrainer.Party[i])
		}
		m.EnemyParty.CalculateCount()
		return
	}
	if trainerID == uint16(constants.TrainerFrontierBrain) {
		m.CreateFrontierBrainPokemon()
		return
	}
	if trainerID >= TrainerRecordMixingFriend && trainerID < TrainerRecordMixingApprentice {
		recIdx := int(trainerID - TrainerRecordMixingFriend)
		if recIdx < len(m.State.TowerRecords) {
			rec := &m.State.TowerRecords[recIdx]
			for j := uint8(0); j < monCount && int(firstMonID+j) < constants.PartySize && int(j) < len(rec.Party); j++ {
				if rec.Party[j].Species != constants.SpeciesNone && rec.Party[j].Level <= level {
					m.CreateBattleTowerMonHandleLevel(&m.EnemyParty.Mons[firstMonID+j], &rec.Party[j], false)
				}
			}
			m.EnemyParty.CalculateCount()
		}
		return
	}
	if trainerID >= TrainerRecordMixingApprentice {
		appIdx := int(trainerID - TrainerRecordMixingApprentice)
		if appIdx < len(m.State.Apprentices) {
			for i := uint8(0); i < constants.FrontierPartySize && int(firstMonID+i) < constants.PartySize; i++ {
				m.CreateApprenticeMon(&m.EnemyParty.Mons[firstMonID+i], &m.State.Apprentices[appIdx], i)
			}
			m.EnemyParty.CalculateCount()
		}
		return
	}

	// Entrenador estándar del Frente Batalla (0..299)
	tr, ok := m.getFacilityTrainer(trainerID)
	if !ok || len(tr.MonSet) == 0 {
		return
	}
	fixedIV := GetFrontierTrainerFixedIVs(trainerID)
	var chosen [constants.MaxFrontierPartySize]constants.FrontierMonID

	var r *rng.RNG
	if m.Session != nil {
		r = m.Session.RNG
	}
	var otID uint32
	if r != nil {
		otID = r.Random32()
	}

	i := uint8(0)
	attempts := 0
	maxAttempts := len(tr.MonSet) * 32
	if maxAttempts < 256 {
		maxAttempts = 256
	}
	for i < monCount && int(firstMonID+i) < constants.PartySize && attempts < maxAttempts {
		attempts++
		idx := 0
		if r != nil {
			idx = int(r.Random()) % len(tr.MonSet)
		} else {
			idx = attempts % len(tr.MonSet)
		}
		monID := tr.MonSet[idx]
		if (level == constants.FrontierMaxLevel50 || level == 20) && monID > constants.FrontierMonsHighTier {
			continue
		}
		fmon, ok := m.getFacilityMon(monID)
		if !ok {
			continue
		}

		// Sin especies duplicadas
		dup := false
		for j := uint8(0); j < i+firstMonID; j++ {
			if m.EnemyParty.Mons[j].Box.Species == fmon.Species {
				dup = true
				break
			}
		}
		if dup {
			continue
		}

		// Sin objetos equipados duplicados (salvo ItemNone)
		for j := uint8(0); j < i+firstMonID; j++ {
			if m.EnemyParty.Mons[j].Box.HeldItem != constants.ItemNone &&
				m.EnemyParty.Mons[j].Box.HeldItem == fmon.HeldItem {
				dup = true
				break
			}
		}
		if dup {
			continue
		}

		// Sin índice monID duplicado
		for j := uint8(0); j < i; j++ {
			if chosen[j] == monID {
				dup = true
				break
			}
		}
		if dup {
			continue
		}

		chosen[i] = monID
		m.CreateFacilityMon(&fmon, uint16(level), fixedIV, otID, 0, &m.EnemyParty.Mons[firstMonID+i])
		i++
	}
	m.EnemyParty.CalculateCount()
}

// CreateFacilityMon construye un entity.Pokemon completo desde un model.TrainerMon del Frente
// (PBH: CreateFacilityMon en src/battle_frontier.c:309-395).
func (m *FrontierManager) CreateFacilityMon(
	fmon *model.TrainerMon,
	level uint16,
	fixedIV uint8,
	otID uint32,
	flags constants.CreateFacilityMonFlag,
	dst *entity.Pokemon,
) {
	if fmon == nil || dst == nil {
		return
	}
	var r *rng.RNG
	var snap *catalog.CatalogSnapshot
	if m != nil && m.Session != nil {
		r = m.Session.RNG
		snap = m.Session.Snapshot
	}

	ball := fmon.Ball
	if ball == 0xFF {
		if r != nil {
			ball = constants.PokeBall(r.Random() % uint16(constants.PokeBallCount))
		} else {
			ball = constants.BallPoke
		}
	}

	genderArg := uint8(constants.MonGenderRandom)
	switch fmon.Gender {
	case constants.TrainerMonMale:
		genderArg = uint8(constants.MonMale)
	case constants.TrainerMonFemale:
		genderArg = uint8(constants.MonFemale)
	}

	var personality uint32
	if r != nil {
		personality = entity.GetMonPersonality(r, snap, fmon.Species, genderArg, fmon.Nature, entity.RandomUnownLetter)
	}

	ctx := entity.DefaultCreateContext()
	if m != nil && m.Session != nil {
		ctx.BattleCfg = m.Session.BattleCfg
		ctx.PokemonCfg = m.Session.PokemonCfg
		ctx.GameLanguage = m.Session.GameLang
	}
	if m != nil && m.Profile != nil {
		ctx.PlayerName = m.Profile.Name
		ctx.PlayerOTID = m.Profile.TrainerID()
		ctx.PlayerGender = constants.Gender(m.Profile.Gender)
	}

	entity.CreateMonWithIVs(r, snap, ctx, dst, fmon.Species, uint8(level), personality, entity.OTIDPreset(otID), fixedIV)

	friendship := uint8(constants.MaxFriendship)
	for j := 0; j < constants.MaxMonMoves; j++ {
		mv := fmon.Moves[j]
		if (flags&constants.FlagFrontierMonFactory) != 0 && mv == constants.MoveReturn {
			mv = constants.MoveFrustration
		}
		entity.SetMonMoveSlot(dst, snap, mv, uint8(j))
		if snap != nil && snap.GetMoveInfo(mv).Effect == constants.EffectFrustration {
			friendship = 0
		}
	}
	dst.Box.Friendship = friendship
	dst.Box.HeldItem = fmon.HeldItem

	if fmon.Ability != constants.AbilityNone && snap != nil {
		spInfo := speciesInfo(snap, fmon.Species)
		abilityNum := uint8(0)
		found := false
		for idx, ab := range spInfo.Abilities {
			if ab == fmon.Ability {
				abilityNum = uint8(idx)
				found = true
				break
			}
		}
		if !found {
			abilityNum = 0
		}
		dst.Box.AbilityNum = abilityNum
	}

	dst.Box.EVs = fmon.EV
	if fmon.IV != 0 {
		dst.Box.IVs[constants.StatHP] = uint8(fmon.IV & 0x1F)
		dst.Box.IVs[constants.StatAtk] = uint8((fmon.IV >> 5) & 0x1F)
		dst.Box.IVs[constants.StatDef] = uint8((fmon.IV >> 10) & 0x1F)
		dst.Box.IVs[constants.StatSpeed] = uint8((fmon.IV >> 15) & 0x1F)
		dst.Box.IVs[constants.StatSpAtk] = uint8((fmon.IV >> 20) & 0x1F)
		dst.Box.IVs[constants.StatSpDef] = uint8((fmon.IV >> 25) & 0x1F)
	}
	if fmon.IsShiny {
		if !dst.Box.IsShiny() {
			dst.Box.ShinyModifier = !dst.Box.ShinyModifier
		}
	}
	if fmon.DynamaxLevel > 0 {
		dst.Box.DynamaxLevel = fmon.DynamaxLevel
	}
	if fmon.GigantamaxFactor {
		dst.Box.GigantamaxFactor = true
	}
	if fmon.TeraType != constants.TypeNone {
		dst.Box.TeraType = fmon.TeraType
	}
	dst.Box.Pokeball = ball

	entity.CalculateMonStats(dst, snap, ctx.BattleCfg)
}

func (m *FrontierManager) getFacilityTrainer(trainerID uint16) (model.BattleFrontierTrainer, bool) {
	if m == nil || m.Session == nil || m.Session.Snapshot == nil {
		return model.BattleFrontierTrainer{}, false
	}
	snap := m.Session.Snapshot
	if m.State != nil && m.State.LvlMode == constants.FrontierLvlTent {
		switch m.State.ActiveTentFacility {
		case constants.FrontierFacilityFactory:
			if int(trainerID) < len(snap.BattleTents.SlateportTrainers) {
				return snap.BattleTents.SlateportTrainers[trainerID], true
			}
		case constants.FrontierFacilityPalace:
			if int(trainerID) < len(snap.BattleTents.VerdanturfTrainers) {
				return snap.BattleTents.VerdanturfTrainers[trainerID], true
			}
		case constants.FrontierFacilityArena:
			if int(trainerID) < len(snap.BattleTents.FallarborTrainers) {
				return snap.BattleTents.FallarborTrainers[trainerID], true
			}
		}
		return model.BattleFrontierTrainer{}, false
	}
	tr, ok := snap.FrontierTrainers[constants.FrontierTrainerID(trainerID)]
	return tr, ok
}

func (m *FrontierManager) getFacilityMon(monID constants.FrontierMonID) (model.TrainerMon, bool) {
	if m == nil || m.Session == nil || m.Session.Snapshot == nil {
		return model.TrainerMon{}, false
	}
	snap := m.Session.Snapshot
	if m.State != nil && m.State.LvlMode == constants.FrontierLvlTent {
		switch m.State.ActiveTentFacility {
		case constants.FrontierFacilityFactory:
			if int(monID) < len(snap.BattleTents.SlateportMons) {
				return snap.BattleTents.SlateportMons[monID], true
			}
		case constants.FrontierFacilityPalace:
			if int(monID) < len(snap.BattleTents.VerdanturfMons) {
				return snap.BattleTents.VerdanturfMons[monID], true
			}
		case constants.FrontierFacilityArena:
			if int(monID) < len(snap.BattleTents.FallarborMons) {
				return snap.BattleTents.FallarborMons[monID], true
			}
		}
		return model.TrainerMon{}, false
	}
	mon, ok := snap.FrontierMons[monID]
	return mon, ok
}
