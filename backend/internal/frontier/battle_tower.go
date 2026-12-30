// PBH Ref: include/battle_tower.h, src/battle_tower.c
// Torre Batalla: desafíos Singles/Doubles/Multi/LinkMulti, selección de oponentes
// (regulares, amigos de mezcla de récords, aprendices, e-Reader, As del Frente),
// récords Emerald/RS con conversión bidireccional y checksums, cintas Winning/Victory,
// y soporte compartido de Tiendas Batalla (SetTentPtrsGetLevel / FillTentTrainerParty).
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
)

// Tablas exactas de clases y gráficos de entrenadores de la Torre Batalla
// (PBH: gTowerMale/FemaleFacilityClasses y gTowerMale/FemaleTrainerGfxIds en src/battle_tower.c:76-184).
var towerMaleFacilityClasses = [30]constants.FacilityClass{
	constants.FacilityClassRuinManiac,
	constants.FacilityClassTuberM,
	constants.FacilityClassCooltrainerM,
	constants.FacilityClassRichBoy,
	constants.FacilityClassPokemaniac,
	constants.FacilityClassSwimmerM,
	constants.FacilityClassBlackBelt,
	constants.FacilityClassGuitarist,
	constants.FacilityClassKindler,
	constants.FacilityClassCamper,
	constants.FacilityClassBugManiac,
	constants.FacilityClassPsychicM,
	constants.FacilityClassGentleman,
	constants.FacilityClassSchoolKidM,
	constants.FacilityClassPokefanM,
	constants.FacilityClassExpertM,
	constants.FacilityClassYoungster,
	constants.FacilityClassFisherman,
	constants.FacilityClassCyclingTriathleteM,
	constants.FacilityClassRunningTriathleteM,
	constants.FacilityClassSwimmingTriathleteM,
	constants.FacilityClassDragonTamer,
	constants.FacilityClassBirdKeeper,
	constants.FacilityClassNinjaBoy,
	constants.FacilityClassSailor,
	constants.FacilityClassCollector,
	constants.FacilityClassPkmnBreederM,
	constants.FacilityClassPkmnRangerM,
	constants.FacilityClassBugCatcher,
	constants.FacilityClassHiker,
}

var towerFemaleFacilityClasses = [20]constants.FacilityClass{
	constants.FacilityClassAromaLady,
	constants.FacilityClassTuberF,
	constants.FacilityClassCooltrainerF,
	constants.FacilityClassHexManiac,
	constants.FacilityClassLady,
	constants.FacilityClassBeauty,
	constants.FacilityClassPsychicF,
	constants.FacilityClassSchoolKidF,
	constants.FacilityClassPokefanF,
	constants.FacilityClassExpertF,
	constants.FacilityClassCyclingTriathleteF,
	constants.FacilityClassRunningTriathleteF,
	constants.FacilityClassSwimmingTriathleteF,
	constants.FacilityClassBattleGirl,
	constants.FacilityClassParasolLady,
	constants.FacilityClassSwimmerF,
	constants.FacilityClassPicnicker,
	constants.FacilityClassPkmnBreederF,
	constants.FacilityClassPkmnRangerF,
	constants.FacilityClassLass,
}

var towerMaleTrainerGfxIDs = [30]constants.ObjEventGfx{
	constants.ObjEventGfxHiker,
	constants.ObjEventGfxTuberM,
	constants.ObjEventGfxMan3,
	constants.ObjEventGfxRichBoy,
	constants.ObjEventGfxManiac,
	constants.ObjEventGfxRunningTriathleteM,
	constants.ObjEventGfxBlackBelt,
	constants.ObjEventGfxMan5,
	constants.ObjEventGfxMan5,
	constants.ObjEventGfxCamper,
	constants.ObjEventGfxManiac,
	constants.ObjEventGfxPsychicM,
	constants.ObjEventGfxGentleman,
	constants.ObjEventGfxSchoolKidM,
	constants.ObjEventGfxPokefanM,
	constants.ObjEventGfxExpertM,
	constants.ObjEventGfxYoungster,
	constants.ObjEventGfxFisherman,
	constants.ObjEventGfxCyclingTriathleteM,
	constants.ObjEventGfxRunningTriathleteM,
	constants.ObjEventGfxRunningTriathleteM,
	constants.ObjEventGfxMan3,
	constants.ObjEventGfxMan5,
	constants.ObjEventGfxNinjaBoy,
	constants.ObjEventGfxSailor,
	constants.ObjEventGfxManiac,
	constants.ObjEventGfxMan4,
	constants.ObjEventGfxCamper,
	constants.ObjEventGfxBugCatcher,
	constants.ObjEventGfxHiker,
}

var towerFemaleTrainerGfxIDs = [20]constants.ObjEventGfx{
	constants.ObjEventGfxWoman2,
	constants.ObjEventGfxTuberF,
	constants.ObjEventGfxWoman5,
	constants.ObjEventGfxHexManiac,
	constants.ObjEventGfxWoman2,
	constants.ObjEventGfxBeauty,
	constants.ObjEventGfxLass,
	constants.ObjEventGfxGirl3,
	constants.ObjEventGfxPokefanF,
	constants.ObjEventGfxExpertF,
	constants.ObjEventGfxCyclingTriathleteF,
	constants.ObjEventGfxRunningTriathleteF,
	constants.ObjEventGfxRunningTriathleteF,
	constants.ObjEventGfxGirl3,
	constants.ObjEventGfxWoman5,
	constants.ObjEventGfxRunningTriathleteF,
	constants.ObjEventGfxPicnicker,
	constants.ObjEventGfxWoman2,
	constants.ObjEventGfxPicnicker,
	constants.ObjEventGfxLass,
}

var towerWinStreakFlags = [constants.FrontierModeCount][constants.FrontierLvlModeCount]constants.FrontierStreakFlag{
	constants.FrontierModeSingles:    {constants.StreakTowerSingles50, constants.StreakTowerSinglesOpen},
	constants.FrontierModeDoubles:    {constants.StreakTowerDoubles50, constants.StreakTowerDoublesOpen},
	constants.FrontierModeMultis:     {constants.StreakTowerMultis50, constants.StreakTowerMultisOpen},
	constants.FrontierModeLinkMultis: {constants.StreakTowerLinkMultis50, constants.StreakTowerLinkMultisOpen},
}

var battleTowerPartySizes = [constants.FrontierModeCount]uint8{
	constants.FrontierModeSingles:    constants.FrontierPartySize,
	constants.FrontierModeDoubles:    constants.FrontierDoublesPartySize,
	constants.FrontierModeMultis:     constants.FrontierMultiPartySize,
	constants.FrontierModeLinkMultis: constants.FrontierMultiPartySize,
}

// GetTowerPartySizeForMode devuelve el número de Pokémon por jugador para battleMode.
func GetTowerPartySizeForMode(battleMode constants.FrontierMode) uint8 {
	if battleMode < constants.FrontierModeCount {
		return battleTowerPartySizes[battleMode]
	}
	return constants.FrontierPartySize
}

// CallBattleTowerFunc despacha todas las subfunciones BATTLE_TOWER_FUNC_*
// (PBH: CallBattleTowerFunc en src/battle_tower.c:762-765).
func (m *FrontierManager) CallBattleTowerFunc(fn constants.BattleTowerFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
	}

	switch fn {
	case constants.BattleTowerFuncInit:
		m.InitTowerChallenge()
	case constants.BattleTowerFuncGetData:
		m.getTowerData(constants.TowerData(arg5))
	case constants.BattleTowerFuncSetData:
		m.setTowerData(constants.TowerData(arg5), arg6)
	case constants.BattleTowerFuncSetOpponent:
		m.SetNextTowerOpponent()
	case constants.BattleTowerFuncSetBattleWon:
		m.SetTowerBattleWon()
	case constants.BattleTowerFuncGiveRibbons:
		m.AwardBattleTowerRibbons()
	case constants.BattleTowerFuncSave:
		m.SaveTowerChallenge(constants.ChallengeStatus(arg5))
	case constants.BattleTowerFuncGetOpponentIntro, constants.BattleTowerFuncGetOpponentIntro2:
		m.CopyFrontierTrainerText(constants.FrontierBeforeText, m.State.OpponentA)
	case constants.BattleTowerFuncNOP, constants.BattleTowerFuncNOP2:
	case constants.BattleTowerFuncLoadPartners:
		m.LoadMultiPartnerCandidatesData()
	case constants.BattleTowerFuncPartnerMsg:
	case constants.BattleTowerFuncLoadLinkOpponents:
		m.SetNextTowerOpponent()
	case constants.BattleTowerFuncTryCloseLink:
	case constants.BattleTowerFuncSetPartnerGfx:
		m.SetBattleFacilityTrainerGfxID(m.State.PartnerTrainerID, 1)
	case constants.BattleTowerFuncSetInterviewData:
		m.SetTowerInterviewData()
	}
}

// InitTowerChallenge inicializa un nuevo reto en la Torre Batalla (PBH: InitTowerChallenge en src/battle_tower.c:767-783).
func (m *FrontierManager) InitTowerChallenge() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	m.State.ChallengeStatus = 0
	m.State.CurChallengeBattleNum = 0
	m.State.ChallengePaused = false
	m.State.DisableRecordBattle = false
	m.ResetFrontierTrainerIds()
	if bm < constants.FrontierModeCount && lvl < constants.FrontierLvlModeCount {
		if (m.State.WinStreakActiveFlags & towerWinStreakFlags[bm][lvl]) == 0 {
			m.State.TowerWinStreaks[bm][lvl] = 0
		}
	}
	if m.Session != nil && m.Session.Movement != nil {
		loc := m.Session.Movement.Location
		m.Session.Movement.SetDynamicWarp(loc.MapGroup, loc.MapNum, constants.WarpIDNone)
	}
	m.State.OpponentA = 0
}

func (m *FrontierManager) getTowerData(field constants.TowerData) {
	ws := m.ws()
	if ws == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	switch field {
	case constants.TowerDataWinStreak:
		ws.SpecialVarResult = m.GetCurrentBattleTowerWinStreak(lvl, bm)
	case constants.TowerDataWinStreakActive:
		if bm < constants.FrontierModeCount && lvl < constants.FrontierLvlModeCount &&
			(m.State.WinStreakActiveFlags&towerWinStreakFlags[bm][lvl]) != 0 {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	case constants.TowerDataLvlMode:
		ws.SpecialVarResult = uint16(m.State.TowerLvlMode)
	}
}

func (m *FrontierManager) setTowerData(field constants.TowerData, val uint16) {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	switch field {
	case constants.TowerDataWinStreak:
		if bm < constants.FrontierModeCount && lvl < constants.FrontierLvlModeCount {
			m.State.TowerWinStreaks[bm][lvl] = val
		}
	case constants.TowerDataWinStreakActive:
		if bm < constants.FrontierModeCount && lvl < constants.FrontierLvlModeCount {
			if val != 0 {
				m.State.WinStreakActiveFlags |= towerWinStreakFlags[bm][lvl]
			} else {
				m.State.WinStreakActiveFlags &^= towerWinStreakFlags[bm][lvl]
			}
		}
	case constants.TowerDataLvlMode:
		m.State.TowerLvlMode = constants.FrontierLevelMode(val)
	}
}

// GetCurrentBattleTowerWinStreak devuelve la racha actual para lvlMode y battleMode
// (PBH: GetCurrentBattleTowerWinStreak en src/battle_tower.c:1968-1972).
func (m *FrontierManager) GetCurrentBattleTowerWinStreak(lvl constants.FrontierLevelMode, bm constants.FrontierMode) uint16 {
	if m == nil || m.State == nil || bm >= constants.FrontierModeCount || lvl >= constants.FrontierLvlModeCount {
		return 0
	}
	return m.State.TowerWinStreaks[bm][lvl]
}

// SetTowerBattleWon incrementa TowerNumWins (tope MaxStreak) (PBH: SetTowerBattleWon en src/battle_tower.c:830-844).
func (m *FrontierManager) SetTowerBattleWon() {
	if m == nil || m.State == nil {
		return
	}
	if m.State.TowerNumWins < constants.MaxStreak {
		m.State.TowerNumWins++
	}
}

// SetNextTowerOpponent selecciona el siguiente oponente sin repetir en el reto actual
// (PBH: SetNextTowerOpponent en src/battle_tower.c:914-967).
func (m *FrontierManager) SetNextTowerOpponent() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	streak := m.GetCurrentBattleTowerWinStreak(lvl, bm)
	challengeNum := uint8(streak / constants.FrontierStagesPerChallenge)
	battleNum := uint8(m.State.CurChallengeBattleNum)

	var tid uint16
	for attempt := 0; attempt < 256; attempt++ {
		tid = m.GetRandomScaledFrontierTrainerID(challengeNum, battleNum)
		dup := false
		for i := uint8(0); i < battleNum && int(i) < len(m.State.TrainerIDs); i++ {
			if m.State.TrainerIDs[i] == tid {
				dup = true
				break
			}
		}
		if !dup {
			break
		}
	}
	m.State.OpponentA = tid
	if int(battleNum) < len(m.State.TrainerIDs) {
		m.State.TrainerIDs[battleNum] = tid
	}
	m.SetBattleFacilityTrainerGfxID(tid, 0)
	return tid
}

// SetNextBattleTentOpponent elige un entrenador de Tienda Batalla sin repetir (PBH: SetNextBattleTentOpponent).
func (m *FrontierManager) SetNextBattleTentOpponent() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	battleNum := int(m.State.CurChallengeBattleNum)
	var tid uint16
	for attempt := 0; attempt < 128; attempt++ {
		if m.Session != nil && m.Session.RNG != nil {
			tid = m.Session.RNG.Random() % uint16(constants.NumBattleTentTrainers)
		} else {
			tid = uint16(attempt % int(constants.NumBattleTentTrainers))
		}
		dup := false
		for i := 0; i < battleNum && i < len(m.State.TrainerIDs); i++ {
			if m.State.TrainerIDs[i] == tid {
				dup = true
				break
			}
		}
		if !dup {
			break
		}
	}
	m.State.OpponentA = tid
	if battleNum < len(m.State.TrainerIDs) {
		m.State.TrainerIDs[battleNum] = tid
	}
	m.SetBattleFacilityTrainerGfxID(tid, 0)
	return tid
}

// SaveCurrentTowerWinStreak actualiza el récord de Torre Batalla si la racha actual lo supera
// (PBH: SaveCurrentWinStreak en src/battle_tower.c:1092-1100).
func (m *FrontierManager) SaveCurrentTowerWinStreak() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm < constants.FrontierModeCount && lvl < constants.FrontierLvlModeCount {
		if m.State.TowerWinStreaks[bm][lvl] > m.State.TowerRecordWinStreaks[bm][lvl] {
			m.State.TowerRecordWinStreaks[bm][lvl] = m.State.TowerWinStreaks[bm][lvl]
		}
	}
}

// SaveTowerChallenge guarda el estado del reto y el récord del jugador en Torre Batalla
// (PBH: SaveTowerChallenge en src/battle_tower.c:1150-1164).
func (m *FrontierManager) SaveTowerChallenge(status constants.ChallengeStatus) {
	if m == nil || m.State == nil {
		return
	}
	m.ClearEnemyPartyAfterChallenge()
	m.State.ChallengeStatus = status
	if ws := m.ws(); ws != nil {
		ws.VarSet(constants.VarTempChallengeStatus, 0)
	}
	m.State.ChallengePaused = true
	m.SaveCurrentTowerWinStreak()
	m.SaveGameFrontier()
}

// AwardBattleTowerRibbons otorga Cinta Victoria (Lv50) o Cinta Triunfo (Nivel Libre) al superar 55 victorias
// y dispara Spot the Cuties si el mejor Pokémon supera 4 cintas
// (PBH: AwardBattleTowerRibbons en src/battle_tower.c:1726-1780, usando BUGFIX MAX_FRONTIER_PARTY_SIZE=4).
func (m *FrontierManager) AwardBattleTowerRibbons() bool {
	if m == nil || m.State == nil {
		return false
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	monCount := GetTowerPartySizeForMode(bm)
	ws := m.ws()

	awarded := false
	type ribbonCounter struct {
		partyIndex int
		count      uint32
	}
	var ribbons [constants.MaxFrontierPartySize]ribbonCounter

	if m.GetCurrentBattleTowerWinStreak(lvl, bm) > 55 {
		for i := uint8(0); i < monCount && int(i) < constants.MaxFrontierPartySize; i++ {
			if m.State.SelectedPartyMons[i] == 0 {
				continue
			}
			pIdx := int(m.State.SelectedPartyMons[i] - 1)
			if pIdx < 0 || pIdx >= constants.PartySize {
				continue
			}
			ribbons[i].partyIndex = pIdx
			mon := &m.State.SavedPartyBackup.Mons[pIdx]
			if !mon.Box.HasSpecies {
				continue
			}
			if lvl != constants.FrontierLvl50 {
				if !mon.Box.VictoryRibbon {
					mon.Box.VictoryRibbon = true
					awarded = true
					ribbons[i].count = mon.Box.RibbonCount()
				}
			} else {
				if !mon.Box.WinningRibbon {
					mon.Box.WinningRibbon = true
					awarded = true
					ribbons[i].count = mon.Box.RibbonCount()
				}
			}
		}
	}

	if awarded {
		if ws != nil {
			ws.IncrementGameStat(constants.GameStatReceivedRibbons)
			ws.SpecialVarResult = 1
		}
		for i := uint8(1); i < monCount && int(i) < constants.MaxFrontierPartySize; i++ {
			if ribbons[i].count > ribbons[0].count {
				ribbons[0], ribbons[i] = ribbons[i], ribbons[0]
			}
		}
		if ribbons[0].count > uint32(constants.NumCutiesRibbons) && m.Session != nil && m.Session.Social != nil && m.Session.Social.TV != nil {
			var tvState *tv.TVState = m.Session.Social.TV
			ribbonID := uint8(constants.WinningRibbon)
			if lvl != constants.FrontierLvl50 {
				ribbonID = uint8(constants.VictoryRibbon)
			}
			var name string
			var tid uint32
			if m.Profile != nil {
				name = m.Profile.Name
				tid = m.Profile.TrainerID()
			}
			tvState.TryPutSpotTheCutiesOnAir(&m.State.SavedPartyBackup.Mons[ribbons[0].partyIndex], ribbonID, name, tid, m.Session.GameLang)
		}
	} else if ws != nil {
		ws.SpecialVarResult = 0
	}
	return awarded
}

// LoadMultiPartnerCandidatesData selecciona los 5 entrenadores candidatos a compañero Multi
// (PBH: LoadMultiPartnerCandidatesData en src/battle_tower.c:1229-1372).
func (m *FrontierManager) LoadMultiPartnerCandidatesData() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	streak := m.GetCurrentBattleTowerWinStreak(lvl, constants.FrontierModeMultis)
	challengeNum := uint8(streak / constants.FrontierStagesPerChallenge)
	for i := 0; i < 5; i++ {
		tid := m.GetRandomScaledFrontierTrainerID(challengeNum, uint8(i))
		m.State.TrainerIDs[12+i] = tid
	}
}

// SetTowerInterviewData almacena datos del combate actual para el reportero de TV de la Torre
// (PBH: SetTowerInterviewData en src/battle_tower.c:1600-1635).
func (m *FrontierManager) SetTowerInterviewData() {
	if m == nil || m.State == nil {
		return
	}
	iv := &m.State.TowerInterview
	if m.Session != nil && m.Session.Party != nil && m.Session.Party.Mons[0].Box.HasSpecies {
		iv.PlayerSpecies = m.Session.Party.Mons[0].Box.Species
	}
	if m.EnemyParty != nil && m.EnemyParty.Mons[0].Box.HasSpecies {
		iv.OpponentSpecies = m.EnemyParty.Mons[0].Box.Species
		iv.OpponentMonNickname = m.EnemyParty.Mons[0].Box.Nickname
	}
	iv.OpponentName = m.GetFrontierTrainerName(m.State.OpponentA)
	if m.Session != nil {
		iv.OpponentLanguage = m.Session.GameLang
	}
}

// CalcEmeraldBattleTowerChecksum calcula el checksum determinista de un EmeraldBattleTowerRecord
// (PBH: CalcEmeraldBattleTowerChecksum en src/battle_tower.c:1935-1946).
func CalcEmeraldBattleTowerChecksum(rec *EmeraldBattleTowerRecord) uint32 {
	if rec == nil {
		return 0
	}
	var sum uint32
	sum += uint32(rec.LvlMode)
	sum += uint32(rec.FacilityClass) << 8
	sum += uint32(rec.WinStreak) << 16
	for _, b := range rec.TrainerID {
		sum = (sum * 31) + uint32(b)
	}
	for _, b := range []byte(rec.Name) {
		sum = (sum * 31) + uint32(b)
	}
	for _, w := range rec.Greeting {
		sum += uint32(w)
	}
	for _, w := range rec.SpeechWon {
		sum += uint32(w)
	}
	for _, w := range rec.SpeechLost {
		sum += uint32(w)
	}
	for _, mon := range rec.Party {
		sum += uint32(mon.Species) ^ mon.Personality ^ mon.OTID ^ uint32(mon.HeldItem)
	}
	sum += uint32(rec.Language)
	rec.Checksum = sum
	return sum
}

// CalcRubyBattleTowerChecksum calcula el checksum determinista de un RSBattleTowerRecord.
func CalcRubyBattleTowerChecksum(rec *RSBattleTowerRecord) uint32 {
	if rec == nil {
		return 0
	}
	var sum uint32
	sum += uint32(rec.LvlMode)
	sum += uint32(rec.FacilityClass) << 8
	sum += uint32(rec.WinStreak) << 16
	for _, b := range rec.TrainerID {
		sum = (sum * 31) + uint32(b)
	}
	for _, b := range []byte(rec.Name) {
		sum = (sum * 31) + uint32(b)
	}
	for _, w := range rec.Greeting {
		sum += uint32(w)
	}
	for _, mon := range rec.Party {
		sum += uint32(mon.Species) ^ mon.Personality ^ mon.OTID ^ uint32(mon.HeldItem)
	}
	rec.Checksum = sum
	return sum
}

// ValidateBattleTowerRecordChecksums limpia cualquier registro de Torre Batalla cuyo checksum no coincida
// (PBH: ValidateBattleTowerRecordChecksums en src/battle_tower.c:1638-1655).
func (m *FrontierManager) ValidateBattleTowerRecordChecksums() {
	if m == nil || m.State == nil {
		return
	}
	for i := range m.State.TowerRecords {
		rec := &m.State.TowerRecords[i]
		if rec.Name == "" && rec.WinStreak == 0 {
			continue
		}
		saved := rec.Checksum
		if CalcEmeraldBattleTowerChecksum(rec) != saved {
			*rec = EmeraldBattleTowerRecord{}
		}
	}
}

// PutNewBattleTowerRecord inserta o actualiza un registro recibido por mezcla de récords
// manteniendo hasta BattleTowerRecordCount (5) entradas (PBH: PutNewBattleTowerRecord en src/battle_tower.c:969-1060).
func (m *FrontierManager) PutNewBattleTowerRecord(rec *EmeraldBattleTowerRecord) {
	if m == nil || m.State == nil || rec == nil {
		return
	}
	CalcEmeraldBattleTowerChecksum(rec)
	// Reemplazar si ya existe mismo TrainerID + Name
	for i := range m.State.TowerRecords {
		cur := &m.State.TowerRecords[i]
		if cur.TrainerID == rec.TrainerID && cur.Name == rec.Name {
			*cur = *rec
			return
		}
	}
	// Buscar ranura vacía
	for i := range m.State.TowerRecords {
		if m.State.TowerRecords[i].Name == "" {
			m.State.TowerRecords[i] = *rec
			return
		}
	}
	// Sobrescribir la ranura con menor racha
	minIdx := 0
	for i := 1; i < len(m.State.TowerRecords); i++ {
		if m.State.TowerRecords[i].WinStreak < m.State.TowerRecords[minIdx].WinStreak {
			minIdx = i
		}
	}
	m.State.TowerRecords[minIdx] = *rec
}

// RubyBattleTowerRecordToEmerald convierte un registro RS a Emerald (PBH: src/battle_tower.c:1788-1845, con UBFIX en tabla de clases).
func RubyBattleTowerRecordToEmerald(src *RSBattleTowerRecord, dst *EmeraldBattleTowerRecord) bool {
	if src == nil || dst == nil {
		return false
	}
	validMons := 0
	for i := 0; i < constants.FrontierPartySize; i++ {
		if src.Party[i].Species != constants.SpeciesNone {
			validMons++
		}
	}
	if validMons != constants.FrontierPartySize {
		*dst = EmeraldBattleTowerRecord{}
		return false
	}
	*dst = EmeraldBattleTowerRecord{
		LvlMode:       src.LvlMode,
		FacilityClass: src.FacilityClass,
		WinStreak:     src.WinStreak,
		Name:          src.Name,
		TrainerID:     src.TrainerID,
		Greeting:      src.Greeting,
		Language:      constants.LanguageSpanish,
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		dst.Party[i] = src.Party[i]
	}
	CalcEmeraldBattleTowerChecksum(dst)
	return true
}

// EmeraldBattleTowerRecordToRuby convierte un registro Emerald a formato RS (PBH: src/battle_tower.c:1847-1905).
func EmeraldBattleTowerRecordToRuby(src *EmeraldBattleTowerRecord, dst *RSBattleTowerRecord) bool {
	if src == nil || dst == nil {
		return false
	}
	validMons := 0
	for i := 0; i < constants.FrontierPartySize; i++ {
		if src.Party[i].Species != constants.SpeciesNone {
			validMons++
		}
	}
	if validMons != constants.FrontierPartySize {
		*dst = RSBattleTowerRecord{}
		return false
	}
	*dst = RSBattleTowerRecord{
		LvlMode:       src.LvlMode,
		FacilityClass: src.FacilityClass,
		WinStreak:     src.WinStreak,
		Name:          src.Name,
		TrainerID:     src.TrainerID,
		Greeting:      src.Greeting,
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		dst.Party[i] = src.Party[i]
	}
	CalcRubyBattleTowerChecksum(dst)
	return true
}

// CreateBattleTowerMon reconstruye un entity.Pokemon desde un BattleTowerPokemon
// (PBH: CreateBattleTowerMon en src/pokemon.c / battle_tower.c).
func (m *FrontierManager) CreateBattleTowerMon(dst *entity.Pokemon, src *BattleTowerPokemon) {
	m.CreateBattleTowerMonHandleLevel(dst, src, true)
}

// CreateBattleTowerMonHandleLevel reconstruye un entity.Pokemon opcionalmente ajustando su nivel al límite de la instalación.
func (m *FrontierManager) CreateBattleTowerMonHandleLevel(dst *entity.Pokemon, src *BattleTowerPokemon, resetLevel bool) {
	if dst == nil || src == nil || src.Species == constants.SpeciesNone {
		return
	}
	lvl := src.Level
	if resetLevel || lvl == 0 {
		lvl = m.SetFacilityPtrsGetLevel()
	}
	var snap = m.Session.Snapshot
	var r = m.Session.RNG
	ctx := entity.DefaultCreateContext()
	if m.Session != nil {
		ctx.BattleCfg = m.Session.BattleCfg
		ctx.PokemonCfg = m.Session.PokemonCfg
		ctx.GameLanguage = m.Session.GameLang
	}
	entity.CreateMonWithIVs(r, snap, ctx, dst, src.Species, lvl, src.Personality, entity.OTIDPreset(src.OTID), 0)
	dst.Box.HeldItem = src.HeldItem
	dst.Box.PPBonuses = src.PPBonuses
	dst.Box.EVs = src.EVs
	dst.Box.IVs = src.IVs
	dst.Box.AbilityNum = src.AbilityNum
	dst.Box.Friendship = src.Friendship
	if src.Nickname != "" {
		dst.Box.Nickname = src.Nickname
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		entity.SetMonMoveSlot(dst, snap, src.Moves[i], uint8(i))
	}
	entity.CalculateMonStats(dst, snap, ctx.BattleCfg)
}

// SetTentPtrsGetLevel fija las tablas de la Tienda Batalla activa y devuelve el nivel de combate
// (PBH: SetTentPtrsGetLevel en src/battle_tower.c:2024-2058).
func (m *FrontierManager) SetTentPtrsGetLevel() uint8 {
	if m == nil || m.State == nil {
		return constants.TentMinLevel
	}
	m.State.InTentMode = true
	m.State.ActiveTentFacility = m.curFacility()
	lvl := m.GetHighestLevelInPlayerParty()
	if lvl < constants.TentMinLevel {
		lvl = constants.TentMinLevel
	}
	if m.State.ActiveTentFacility == constants.FrontierFacilityFactory {
		// Tienda Portual siempre combate a nivel 30 con Pokémon de alquiler
		return constants.TentMinLevel
	}
	return lvl
}

// FillTentTrainerParty rellena el equipo enemigo en Tienda Verdegal o Pardal
// (PBH: FillTentTrainerParty en src/battle_tower.c:1062-1066).
func (m *FrontierManager) FillTentTrainerParty(monsCount uint8) {
	if m == nil || m.State == nil || m.EnemyParty == nil {
		return
	}
	m.State.InTentMode = true
	m.State.ActiveTentFacility = m.curFacility()
	m.EnemyParty.Zero()
	m.fillTrainerParty(m.State.OpponentA, 0, monsCount)
}
