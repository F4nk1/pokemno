// PBH Ref: include/battle_factory.h, src/battle_factory.c
// Fábrica Batalla: alquiler inicial de 6 Pokémon por tier, intercambio post-combate,
// generación de equipo rival y de Noland, pistas de tipo/estilo de combate, IVs fijos
// escalados y selección de flags de IA.
//
// Correcciones documentadas de bugs PBH (`#ifdef BUGFIX` en src/battle_factory.c):
//   - GetFactoryMonFixedIV: acota `challengeNum >= len(fixedIVTable)` (evita lectura OOB en ronda 9).
//   - FillFactoryFrontierTrainerParty: usa `factoryWinStreaks` en lugar de `towerWinStreaks`.
//
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

var factoryRequiredMoveCounts = [constants.FactoryNumStyles - 1]uint8{
	constants.FactoryStylePreparation - 1:   3,
	constants.FactoryStyleSlowSteady - 1:    3,
	constants.FactoryStyleEndurance - 1:     3,
	constants.FactoryStyleHighRisk - 1:      2,
	constants.FactoryStyleWeakening - 1:     2,
	constants.FactoryStyleUnpredictable - 1: 2,
	constants.FactoryStyleWeather - 1:       2,
}

var factoryWinStreakFlags = [2][constants.FrontierLvlModeCount]constants.FrontierStreakFlag{
	{constants.StreakFactorySingles50, constants.StreakFactorySinglesOpen},
	{constants.StreakFactoryDoubles50, constants.StreakFactoryDoublesOpen},
}

var factoryFixedIVTable = [8][2]uint8{
	{3, 6},
	{6, 9},
	{9, 12},
	{12, 15},
	{15, 18},
	{21, 31},
	{31, 31},
	{31, 31},
}

var factoryInitialRentalMonRanges = [16][2]constants.FrontierMonID{
	// Level 50 (0..7)
	{constants.FrontierMonGrimer, constants.FrontierMonFurret1},
	{constants.FrontierMonDelcatty1, constants.FrontierMonCloyster1},
	{constants.FrontierMonDelcatty2, constants.FrontierMonCloyster2},
	{constants.FrontierMonDugtrio1, constants.FrontierMonSlaking1},
	{constants.FrontierMonDugtrio2, constants.FrontierMonSlaking2},
	{constants.FrontierMonDugtrio3, constants.FrontierMonSlaking3},
	{constants.FrontierMonDugtrio4, constants.FrontierMonSlaking4},
	{constants.FrontierMonDugtrio1, constants.FrontierMonsHighTier},
	// Open level (8..15)
	{constants.FrontierMonDugtrio1, constants.FrontierMonSlaking1},
	{constants.FrontierMonDugtrio2, constants.FrontierMonSlaking2},
	{constants.FrontierMonDugtrio3, constants.FrontierMonSlaking3},
	{constants.FrontierMonDugtrio4, constants.FrontierMonSlaking4},
	{constants.FrontierMonDugtrio1, constants.NumFrontierMons - 1},
	{constants.FrontierMonDugtrio1, constants.NumFrontierMons - 1},
	{constants.FrontierMonDugtrio1, constants.NumFrontierMons - 1},
	{constants.FrontierMonDugtrio1, constants.NumFrontierMons - 1},
}

// CallBattleFactoryFunction despacha todas las subfunciones BATTLE_FACTORY_FUNC_*
// (PBH: CallBattleFactoryFunction en src/battle_factory.c:127-130).
func (m *FrontierManager) CallBattleFactoryFunction(fn constants.BattleFactoryFunc) {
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
	case constants.BattleFactoryFuncInit:
		m.InitFactoryChallenge()
	case constants.BattleFactoryFuncGetData:
		m.getBattleFactoryData(constants.FactoryData(arg5))
	case constants.BattleFactoryFuncSetData:
		m.setBattleFactoryData(constants.FactoryData(arg5), arg6)
	case constants.BattleFactoryFuncSave:
		m.SaveFactoryChallenge(constants.ChallengeStatus(arg5))
	case constants.BattleFactoryFuncNull, constants.BattleFactoryFuncNull2:
	case constants.BattleFactoryFuncSelectRentMons:
		if m.Session != nil && m.Session.Party != nil {
			m.Session.Party.Zero()
		}
	case constants.BattleFactoryFuncSwapRentMons:
	case constants.BattleFactoryFuncSetSwapped:
		m.State.PerformedRentalSwap = true
	case constants.BattleFactoryFuncSetOpponentMons:
		m.SetRentalsToOpponentParty()
	case constants.BattleFactoryFuncSetParties:
		m.SetPlayerAndOpponentParties(arg5)
	case constants.BattleFactoryFuncSetOpponentGfx:
		m.SetBattleFacilityTrainerGfxID(m.State.OpponentA, 0)
	case constants.BattleFactoryFuncGenerateOpponentMons:
		m.GenerateFactoryOpponentMons()
	case constants.BattleFactoryFuncGenerateRentalMons:
		m.GenerateFactoryInitialRentalMons()
	case constants.BattleFactoryFuncGetOpponentMonType:
		t := m.GetOpponentMostCommonMonType()
		if ws != nil {
			ws.SpecialVarResult = uint16(t)
		}
	case constants.BattleFactoryFuncGetOpponentStyle:
		st := m.GetOpponentBattleStyle()
		if ws != nil {
			ws.SpecialVarResult = uint16(st)
		}
	case constants.BattleFactoryFuncResetHeldItems:
		m.RestoreFactoryPlayerPartyHeldItems()
	}
}

// InitFactoryChallenge inicializa el desafío de la Fábrica Batalla (PBH: src/battle_factory.c:132-158).
func (m *FrontierManager) InitFactoryChallenge() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	m.State.ChallengeStatus = 0
	m.State.CurChallengeBattleNum = 0
	m.State.ChallengePaused = false
	m.State.DisableRecordBattle = false
	if bm < 2 && lvl < constants.FrontierLvlModeCount {
		if (m.State.WinStreakActiveFlags & factoryWinStreakFlags[bm][lvl]) == 0 {
			m.State.FactoryWinStreaks[bm][lvl] = 0
			m.State.FactoryRentsCount[bm][lvl] = 0
		}
	}
	m.State.PerformedRentalSwap = false
	for i := range m.State.RentalMons {
		m.State.RentalMons[i].MonID = 0xFFFF
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		m.State.TempParty[i] = 0xFFFF
	}
	if m.Session != nil && m.Session.Movement != nil {
		loc := m.Session.Movement.Location
		m.Session.Movement.SetDynamicWarp(loc.MapGroup, loc.MapNum, constants.WarpIDNone)
	}
	m.State.OpponentA = 0
}

func (m *FrontierManager) getBattleFactoryData(field constants.FactoryData) {
	ws := m.ws()
	if ws == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm >= 2 || lvl >= constants.FrontierLvlModeCount {
		return
	}
	switch field {
	case constants.FactoryDataWinStreak:
		ws.SpecialVarResult = m.State.FactoryWinStreaks[bm][lvl]
	case constants.FactoryDataWinStreakActive:
		if (m.State.WinStreakActiveFlags & factoryWinStreakFlags[bm][lvl]) != 0 {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	case constants.FactoryDataWinStreakSwaps:
		ws.SpecialVarResult = m.State.FactoryRentsCount[bm][lvl]
	}
}

func (m *FrontierManager) setBattleFactoryData(field constants.FactoryData, val uint16) {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm >= 2 || lvl >= constants.FrontierLvlModeCount {
		return
	}
	switch field {
	case constants.FactoryDataWinStreak:
		m.State.FactoryWinStreaks[bm][lvl] = val
	case constants.FactoryDataWinStreakActive:
		if val != 0 {
			m.State.WinStreakActiveFlags |= factoryWinStreakFlags[bm][lvl]
		} else {
			m.State.WinStreakActiveFlags &^= factoryWinStreakFlags[bm][lvl]
		}
	case constants.FactoryDataWinStreakSwaps:
		if m.State.PerformedRentalSwap {
			m.State.FactoryRentsCount[bm][lvl] = val
			m.State.PerformedRentalSwap = false
		}
	}
}

// SaveFactoryChallenge guarda el reto de la Fábrica Batalla (PBH: src/battle_factory.c:205-212).
func (m *FrontierManager) SaveFactoryChallenge(status constants.ChallengeStatus) {
	if m == nil || m.State == nil {
		return
	}
	m.ClearEnemyPartyAfterChallenge()
	m.State.ChallengeStatus = status
	if ws := m.ws(); ws != nil {
		ws.VarSet(constants.VarTempChallengeStatus, 0)
	}
	m.State.ChallengePaused = true
	m.SaveGameFrontier()
}

// SwapFactoryRentalMon intercambia el Pokémon de alquiler playerSlot (0..2) por enemySlot (0..2)
// (lógica pura del intercambio de Fábrica / Tienda Portual).
func (m *FrontierManager) SwapFactoryRentalMon(playerSlot, enemySlot int) bool {
	if m == nil || m.State == nil || playerSlot < 0 || playerSlot >= constants.FrontierPartySize || enemySlot < 0 || enemySlot >= constants.FrontierPartySize {
		return false
	}
	m.State.RentalMons[playerSlot] = m.State.RentalMons[constants.FrontierPartySize+enemySlot]
	m.State.PerformedRentalSwap = true
	return true
}

// InBattleFactory devuelve true si el jugador se encuentra en la antesala o sala de la Fábrica
// (PBH: InBattleFactory en src/battle_factory.c:601-605).
func (m *FrontierManager) InBattleFactory() bool {
	if m == nil || m.Session == nil || m.Session.Movement == nil || m.Session.Movement.MapView == nil {
		return false
	}
	lid := m.Session.Movement.MapView.Header.LayoutID
	return lid == constants.LayoutBattleFrontierBattleFactoryPreBattleRoom ||
		lid == constants.LayoutBattleFrontierBattleFactoryBattleRoom
}

// GetFactoryMonFixedIV devuelve el IV fijo escalado según ronda y si es el último combate
// (PBH: GetFactoryMonFixedIV en src/battle_factory.c:633-649, con BUGFIX de límite superior).
func GetFactoryMonFixedIV(challengeNum uint8, isLastBattle bool) uint8 {
	ivSet := int(challengeNum)
	if ivSet >= len(factoryFixedIVTable) {
		ivSet = len(factoryFixedIVTable) - 1
	}
	col := 0
	if isLastBattle {
		col = 1
	}
	return factoryFixedIVTable[ivSet][col]
}

// GetNumPastRentalsRank devuelve el rango 0..5 de alquileres mejorados iniciales según intercambios previos
// (PBH: GetNumPastRentalsRank en src/battle_factory.c:735-755).
func (m *FrontierManager) GetNumPastRentalsRank(bm constants.FrontierMode, lvl constants.FrontierLevelMode) uint8 {
	if m == nil || m.State == nil || bm >= 2 || lvl >= constants.FrontierLvlModeCount {
		return 0
	}
	rents := m.State.FactoryRentsCount[bm][lvl]
	switch {
	case rents < 15:
		return 0
	case rents < 22:
		return 1
	case rents < 29:
		return 2
	case rents < 36:
		return 3
	case rents < 43:
		return 4
	default:
		return 5
	}
}

// GetFactoryAIScripts devuelve las banderas de IA de la Fábrica según racha u oponente As del Frente
// (PBH: GetAiScriptsInBattleFactory en src/battle_factory.c:757-779).
func (m *FrontierManager) GetFactoryAIScripts(_ *bstate.BattleState) uint64 {
	if m == nil || m.State == nil || m.State.LvlMode == constants.FrontierLvlTent {
		return 0
	}
	bm := m.curBattleMode()
	lvl := m.State.LvlMode
	var challengeNum uint16
	if bm < 2 && lvl < constants.FrontierLvlModeCount {
		challengeNum = m.State.FactoryWinStreaks[bm][lvl] / constants.FrontierStagesPerChallenge
	}
	if m.State.OpponentA == uint16(constants.TrainerFrontierBrain) {
		return uint64(constants.AIFlagCheckBadMove | constants.AIFlagTryToFaint | constants.AIFlagCheckViability)
	}
	if challengeNum < 2 {
		return 0
	}
	if challengeNum < 4 {
		return uint64(constants.AIFlagCheckBadMove)
	}
	return uint64(constants.AIFlagCheckBadMove | constants.AIFlagTryToFaint | constants.AIFlagCheckViability)
}

// SetMonMoveAvoidReturn asigna moveArg al Pokémon sustituyendo Return por Frustration
// (PBH: SetMonMoveAvoidReturn en src/battle_factory.c:781-787).
func SetMonMoveAvoidReturn(mon *entity.Pokemon, snap *catalog.CatalogSnapshot, moveArg constants.Move, slot uint8) {
	if moveArg == constants.MoveReturn {
		moveArg = constants.MoveFrustration
	}
	entity.SetMonMoveSlot(mon, snap, moveArg, slot)
}

func (m *FrontierManager) getFactoryMonID(lvlMode constants.FrontierLevelMode, challengeNum uint8, useBetterRange bool) constants.FrontierMonID {
	adder := 0
	if lvlMode != constants.FrontierLvl50 {
		adder = 8
	}
	idx := int(challengeNum)
	if idx < 7 {
		if useBetterRange {
			idx++
		}
	} else {
		idx = 7
	}
	lo := factoryInitialRentalMonRanges[adder+idx][0]
	hi := factoryInitialRentalMonRanges[adder+idx][1]
	span := uint16(hi-lo) + 1
	if m.Session != nil && m.Session.RNG != nil {
		return lo + constants.FrontierMonID(m.Session.RNG.Random()%span)
	}
	return lo
}

// GenerateFactoryInitialRentalMons genera los 6 Pokémon iniciales de alquiler de la Fábrica
// (PBH: GenerateInitialRentalMons en src/battle_factory.c:383-478).
func (m *FrontierManager) GenerateFactoryInitialRentalMons() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Snapshot == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm > constants.FrontierModeDoubles {
		bm = constants.FrontierModeSingles
	}
	var challengeNum uint8
	if lvl < constants.FrontierLvlModeCount {
		challengeNum = uint8(m.State.FactoryWinStreaks[bm][lvl] / constants.FrontierStagesPerChallenge)
	}
	rentalRank := int(m.GetNumPastRentalsRank(bm, lvl))

	var species [constants.PartySize]constants.SpeciesID
	var monIDs [constants.PartySize]constants.FrontierMonID
	var heldItems [constants.PartySize]constants.Item
	currSpecies := constants.SpeciesNone

	i := 0
	for attempts := 0; i < constants.PartySize && attempts < 4096; attempts++ {
		monID := m.getFactoryMonID(lvl, challengeNum, i < rentalRank)
		fmon, ok := m.Session.Snapshot.FrontierMons[monID]
		if !ok || fmon.Species == constants.SpeciesUnown {
			continue
		}
		dup := false
		for j := 0; j < i; j++ {
			if monIDs[j] == monID {
				dup = true
				break
			}
			if species[j] == fmon.Species {
				if currSpecies == constants.SpeciesNone {
					currSpecies = fmon.Species
				} else {
					dup = true
					break
				}
			}
		}
		if dup {
			continue
		}
		for j := 0; j < i; j++ {
			if heldItems[j] != constants.ItemNone && heldItems[j] == fmon.HeldItem {
				if fmon.Species == currSpecies {
					currSpecies = constants.SpeciesNone
				}
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		m.State.RentalMons[i].MonID = monID
		species[i] = fmon.Species
		heldItems[i] = fmon.HeldItem
		monIDs[i] = monID
		i++
	}
}

// GenerateFactoryOpponentMons genera el entrenador y los 3 Pokémon rivales de la Fábrica
// (PBH: GenerateOpponentMons en src/battle_factory.c:239-313).
func (m *FrontierManager) GenerateFactoryOpponentMons() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Snapshot == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm >= 2 {
		bm = constants.FrontierModeSingles
	}
	var challengeNum uint8
	if lvl < constants.FrontierLvlModeCount {
		challengeNum = uint8(m.State.FactoryWinStreaks[bm][lvl] / constants.FrontierStagesPerChallenge)
	}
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
	if int(battleNum) < constants.FrontierStagesPerChallenge-1 && int(battleNum) < len(m.State.TrainerIDs) {
		m.State.TrainerIDs[battleNum] = tid
	}

	var species [constants.FrontierPartySize]constants.SpeciesID
	var heldItems [constants.FrontierPartySize]constants.Item
	i := 0
	for attempts := 0; i < constants.FrontierPartySize && attempts < 4096; attempts++ {
		monID := m.getFactoryMonID(lvl, challengeNum, false)
		fmon, ok := m.Session.Snapshot.FrontierMons[monID]
		if !ok || fmon.Species == constants.SpeciesUnown {
			continue
		}
		if lvl == constants.FrontierLvl50 && monID > constants.FrontierMonsHighTier {
			continue
		}
		dup := false
		for j := 0; j < len(m.State.RentalMons); j++ {
			if rm, ok := m.Session.Snapshot.FrontierMons[m.State.RentalMons[j].MonID]; ok && rm.Species == fmon.Species {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		for k := 0; k < i; k++ {
			if species[k] == fmon.Species {
				dup = true
				break
			}
			if heldItems[k] != constants.ItemNone && heldItems[k] == fmon.HeldItem {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		species[i] = fmon.Species
		heldItems[i] = fmon.HeldItem
		m.State.TempParty[i] = monID
		i++
	}
}

// SetRentalsToOpponentParty copia los 3 Pokémon del rival derrotado a RentalMons[3..5] para el intercambio
// (PBH: SetRentalsToOpponentParty en src/battle_factory.c:320-338).
func (m *FrontierManager) SetRentalsToOpponentParty() {
	if m == nil || m.State == nil || m.EnemyParty == nil {
		return
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		monID := m.State.TempParty[i]
		m.State.RentalMons[constants.FrontierPartySize+i] = RentalMon{
			MonID:       monID,
			IVs:         m.EnemyParty.Mons[i].Box.IVs[constants.StatAtk],
			Personality: m.EnemyParty.Mons[i].Box.Personality,
			AbilityNum:  m.EnemyParty.Mons[i].Box.AbilityNum,
		}
		if fmon, ok := m.getFacilityMon(monID); ok {
			m.EnemyParty.Mons[i].Box.HeldItem = fmon.HeldItem
		}
	}
}

// SetPlayerAndOpponentParties construye el equipo del jugador (y/o rival) desde RentalMons
// (PBH: SetPlayerAndOpponentParties en src/battle_factory.c:340-381).
func (m *FrontierManager) SetPlayerAndOpponentParties(mode uint16) {
	if m == nil || m.State == nil {
		return
	}
	var monLevel uint16
	if m.State.LvlMode == constants.FrontierLvlTent {
		m.State.InTentMode = true
		m.State.ActiveTentFacility = constants.FrontierFacilityFactory
		monLevel = constants.TentMinLevel
	} else {
		m.State.InTentMode = false
		if m.State.LvlMode != constants.FrontierLvl50 {
			monLevel = constants.FrontierMaxLevelOpen
		} else {
			monLevel = constants.FrontierMaxLevel50
		}
	}
	var otID uint32
	if m.Profile != nil {
		otID = m.Profile.TrainerID()
	}

	if mode < 2 && m.Session != nil && m.Session.Party != nil {
		m.Session.Party.Zero()
		for i := 0; i < constants.FrontierPartySize; i++ {
			rm := m.State.RentalMons[i]
			if fmon, ok := m.getFacilityMon(rm.MonID); ok {
				m.CreateFacilityMon(&fmon, monLevel, rm.IVs, otID, constants.FlagFrontierMonFactory, &m.Session.Party.Mons[i])
			}
		}
		m.Session.Party.CalculateCount()
	}
	if (mode == 0 || mode == 2) && m.EnemyParty != nil {
		m.EnemyParty.Zero()
		for i := 0; i < constants.FrontierPartySize; i++ {
			rm := m.State.RentalMons[constants.FrontierPartySize+i]
			if fmon, ok := m.getFacilityMon(rm.MonID); ok {
				m.CreateFacilityMon(&fmon, monLevel, rm.IVs, otID, constants.FlagFrontierMonFactory, &m.EnemyParty.Mons[i])
			}
		}
		m.EnemyParty.CalculateCount()
	}
}

// RestoreFactoryPlayerPartyHeldItems devuelve a los 3 Pokémon alquilados sus objetos originales
// (PBH: RestorePlayerPartyHeldItems en src/battle_factory.c:607-623).
func (m *FrontierManager) RestoreFactoryPlayerPartyHeldItems() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		if fmon, ok := m.getFacilityMon(m.State.RentalMons[i].MonID); ok {
			m.Session.Party.Mons[i].Box.HeldItem = fmon.HeldItem
		}
	}
}

// GetOpponentMostCommonMonType devuelve el tipo predominante único del rival o NumberOfMonTypes si hay empate
// (PBH: GetOpponentMostCommonMonType en src/battle_factory.c:480-528).
func (m *FrontierManager) GetOpponentMostCommonMonType() constants.Type {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Snapshot == nil {
		return constants.NumberOfMonTypes
	}
	var typeCounts [constants.NumberOfMonTypes]uint8
	for i := 0; i < constants.FrontierPartySize; i++ {
		fmon, ok := m.Session.Snapshot.FrontierMons[m.State.TempParty[i]]
		if !ok {
			continue
		}
		sp := speciesInfo(m.Session.Snapshot, fmon.Species)
		if sp.Types[0] < constants.NumberOfMonTypes {
			typeCounts[sp.Types[0]]++
		}
		if sp.Types[1] != sp.Types[0] && sp.Types[1] < constants.NumberOfMonTypes {
			typeCounts[sp.Types[1]]++
		}
	}
	var top0, top1 constants.Type
	for t := constants.Type(1); t < constants.NumberOfMonTypes; t++ {
		if typeCounts[top0] < typeCounts[t] {
			top0 = t
		} else if typeCounts[top0] == typeCounts[t] {
			top1 = t
		}
	}
	if typeCounts[top0] == 0 {
		return constants.NumberOfMonTypes
	}
	if typeCounts[top0] > typeCounts[top1] || top0 == top1 {
		return top0
	}
	return constants.NumberOfMonTypes
}

// GetOpponentBattleStyle determina el estilo de combate predominante del rival en Fábrica
// (PBH: GetOpponentBattleStyle + GetMoveBattleStyle en src/battle_factory.c:530-599).
func (m *FrontierManager) GetOpponentBattleStyle() constants.FactoryStyle {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Snapshot == nil {
		return constants.FactoryStyleNone
	}
	snap := m.Session.Snapshot
	var stylePoints [constants.FactoryNumStyles]uint8
	for i := 0; i < constants.FrontierPartySize; i++ {
		fmon, ok := snap.FrontierMons[m.State.TempParty[i]]
		if !ok {
			continue
		}
		for j := 0; j < constants.MaxMonMoves; j++ {
			st := classifyFactoryMoveStyle(snap, fmon.Moves[j])
			if st < constants.FactoryNumStyles {
				stylePoints[st]++
			}
		}
	}
	result := constants.FactoryStyleNone
	count := 0
	for s := constants.FactoryStyle(1); s < constants.FactoryNumStyles; s++ {
		if stylePoints[s] >= factoryRequiredMoveCounts[s-1] {
			result = s
			count++
		}
	}
	if count > 2 {
		return constants.FactoryNumStyles
	}
	return result
}

func classifyFactoryMoveStyle(snap *catalog.CatalogSnapshot, move constants.Move) constants.FactoryStyle {
	if snap == nil || move == constants.MoveNone {
		return constants.FactoryStyleNone
	}
	mi := snap.GetMoveInfo(move)
	if eff, ok := snap.MoveEffects[mi.Effect]; ok && eff.BattleFactoryStyle != constants.FactoryStyleNone {
		return eff.BattleFactoryStyle
	}
	if snap.IsExplosionMove(move) {
		return constants.FactoryStyleSlowSteady
	}
	switch mi.Effect {
	case constants.EffectTwoTurnsAttack:
		if mi.Accuracy < 100 && mi.Accuracy != 0 {
			return constants.FactoryStyleHighRisk
		}
	case constants.EffectRecoil:
		if snap.GetMoveRecoil(move) >= 33 {
			return constants.FactoryStyleHighRisk
		}
	}
	for _, ae := range mi.AdditionalEffects {
		if ae.Self && (ae.MoveEffect == constants.MoveEffectRecharge || ae.MoveEffect == constants.MoveEffectSpAtkMinus2) {
			return constants.FactoryStyleHighRisk
		}
		if !ae.Self && (ae.MoveEffect == constants.MoveEffectBurn || ae.MoveEffect == constants.MoveEffectParalysis ||
			ae.MoveEffect == constants.MoveEffectPoison || ae.MoveEffect == constants.MoveEffectToxic ||
			ae.MoveEffect == constants.MoveEffectFreezeOrFrostbite(false) || ae.MoveEffect == constants.MoveEffectFreezeOrFrostbite(true) ||
			ae.MoveEffect == constants.MoveEffectSleep) {
			return constants.FactoryStyleSlowSteady
		}
	}
	return constants.FactoryStyleNone
}

// FillFactoryBrainParty genera el equipo aleatorio de Noland (As de la Fábrica) con IVs de challengeNum+2
// (PBH: FillFactoryBrainParty en src/battle_factory.c:651-705).
func (m *FrontierManager) FillFactoryBrainParty() {
	if m == nil || m.State == nil || m.EnemyParty == nil || m.Session == nil || m.Session.Snapshot == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm >= 2 {
		bm = constants.FrontierModeSingles
	}
	var challengeNum uint8
	if lvl < constants.FrontierLvlModeCount {
		challengeNum = uint8(m.State.FactoryWinStreaks[bm][lvl] / constants.FrontierStagesPerChallenge)
	}
	fixedIV := GetFactoryMonFixedIV(challengeNum+2, false)
	monLevel := m.SetFacilityPtrsGetLevel()
	var otID uint32
	if m.Profile != nil {
		otID = m.Profile.TrainerID()
	}

	var species [constants.FrontierPartySize]constants.SpeciesID
	var heldItems [constants.FrontierPartySize]constants.Item
	i := 0
	for attempts := 0; i < constants.FrontierPartySize && attempts < 4096; attempts++ {
		monID := m.getFactoryMonID(lvl, challengeNum, false)
		fmon, ok := m.Session.Snapshot.FrontierMons[monID]
		if !ok || fmon.Species == constants.SpeciesUnown {
			continue
		}
		if monLevel == constants.FrontierMaxLevel50 && monID > constants.FrontierMonsHighTier {
			continue
		}
		dup := false
		for j := 0; j < len(m.State.RentalMons); j++ {
			if m.State.RentalMons[j].MonID == monID {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		for k := 0; k < i; k++ {
			if species[k] == fmon.Species || (heldItems[k] != constants.ItemNone && heldItems[k] == fmon.HeldItem) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		species[i] = fmon.Species
		heldItems[i] = fmon.HeldItem
		m.CreateFacilityMon(&fmon, uint16(monLevel), fixedIV, otID, constants.FlagFrontierMonFactory, &m.EnemyParty.Mons[i])
		i++
	}
	m.EnemyParty.CalculateCount()
}

// FillFactoryTrainerParty rellena el equipo enemigo de la Fábrica o Tienda Portual
// (PBH: FillFactoryTrainerParty en src/battle_factory.c:789-881, con BUGFIX usando factoryWinStreaks).
func (m *FrontierManager) FillFactoryTrainerParty() {
	if m == nil || m.State == nil || m.EnemyParty == nil {
		return
	}
	m.EnemyParty.Zero()
	var otID uint32
	if m.Profile != nil {
		otID = m.Profile.TrainerID()
	}

	if m.State.LvlMode == constants.FrontierLvlTent {
		m.State.InTentMode = true
		m.State.ActiveTentFacility = constants.FrontierFacilityFactory
		for i := 0; i < constants.FrontierPartySize; i++ {
			if fmon, ok := m.getFacilityMon(m.State.TempParty[i]); ok {
				m.CreateFacilityMon(&fmon, constants.TentMinLevel, 0, otID, 0, &m.EnemyParty.Mons[i])
			}
		}
		m.EnemyParty.CalculateCount()
		return
	}

	tid := m.State.OpponentA
	if tid == TrainerEReader {
		for i := 0; i < constants.FrontierPartySize; i++ {
			m.CreateBattleTowerMon(&m.EnemyParty.Mons[i], &m.State.EReaderTrainer.Party[i])
		}
		m.EnemyParty.CalculateCount()
		return
	}
	if tid == uint16(constants.TrainerFrontierBrain) {
		m.FillFactoryBrainParty()
		return
	}

	fixedIV := uint8(constants.MaxPerStatIVs)
	if tid < FrontierTrainersCount {
		lvl := m.State.LvlMode
		bm := m.curBattleMode()
		if bm >= 2 {
			bm = constants.FrontierModeSingles
		}
		var challengeNum uint8
		if lvl < constants.FrontierLvlModeCount {
			// BUGFIX respecto a PBH src/battle_factory.c:800: usa racha de Factory en vez de Tower Lv50.
			challengeNum = uint8(m.State.FactoryWinStreaks[bm][lvl] / constants.FrontierStagesPerChallenge)
		}
		isLast := m.State.CurChallengeBattleNum >= constants.FrontierStagesPerChallenge-1
		fixedIV = GetFactoryMonFixedIV(challengeNum, isLast)
	}

	level := m.SetFacilityPtrsGetLevel()
	for i := 0; i < constants.FrontierPartySize; i++ {
		if fmon, ok := m.getFacilityMon(m.State.TempParty[i]); ok {
			m.CreateFacilityMon(&fmon, uint16(level), fixedIV, otID, constants.FlagFrontierMonFactory, &m.EnemyParty.Mons[i])
		}
	}
	m.EnemyParty.CalculateCount()
}
