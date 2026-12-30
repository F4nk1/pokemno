// PBH Ref: include/battle_pike.h, src/battle_pike.c
// Sierpe Batalla: 14 salas encadenadas con 3 caminos, pistas de la asistente,
// salas de estado (Kirlia/Dusclops con inmunidades de tipo y habilidad), curación
// parcial/total, combates sencillos/difíciles/dobles, encuentros salvajes propios
// (Seviper/Milotic/Dusclops/Electrode/Breloom/Wobbuffet) y aparición de Fortunia.
// Nota de portado: se descarta el efecto visual GBA StatusInflictionScreenFlash.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

type pikeWildMonDef struct {
	Species    constants.SpeciesID
	LevelDelta uint8
	Moves      [constants.MaxMonMoves]constants.Move
}

type pikeRoomNPCDef struct {
	GraphicsID constants.ObjEventGfx
	SpeechID1  uint8
	SpeechID2  uint8
	SpeechID3  uint8
}

// Tablas exactas de Pokémon salvajes de la Sierpe Batalla (PBH: sWildMons en src/battle_pike.c:89-243).
var pikeWildMons = [constants.FrontierLvlModeCount][4][3]pikeWildMonDef{
	constants.FrontierLvl50: {
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MoveBodySlam, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveSurf}},
			{Species: constants.SpeciesDusclops, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveWillOWisp, constants.MoveMeanLook, constants.MoveToxic, constants.MoveShadowPunch}},
		},
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MoveBodySlam, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveSurf}},
			{Species: constants.SpeciesElectrode, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveExplosion, constants.MoveSelfDestruct, constants.MoveThunder, constants.MoveToxic}},
		},
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MoveBodySlam, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveSurf}},
			{Species: constants.SpeciesBreloom, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveSpore, constants.MoveStunSpore, constants.MovePoisonPowder, constants.MoveHiddenPower}},
		},
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MoveBodySlam, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveSurf}},
			{Species: constants.SpeciesWobbuffet, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveCounter, constants.MoveMirrorCoat, constants.MoveSafeguard, constants.MoveDestinyBond}},
		},
	},
	constants.FrontierLvlOpen: {
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MovePoisonFang, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveIceBeam}},
			{Species: constants.SpeciesDusclops, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveWillOWisp, constants.MoveMeanLook, constants.MoveToxic, constants.MoveIceBeam}},
		},
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MovePoisonFang, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveIceBeam}},
			{Species: constants.SpeciesElectrode, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveExplosion, constants.MoveSelfDestruct, constants.MoveThunder, constants.MoveToxic}},
		},
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MovePoisonFang, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveIceBeam}},
			{Species: constants.SpeciesBreloom, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveSpore, constants.MoveStunSpore, constants.MovePoisonPowder, constants.MoveHiddenPower}},
		},
		{
			{Species: constants.SpeciesSeviper, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveGlare, constants.MovePoisonFang, constants.MoveSludgeBomb}},
			{Species: constants.SpeciesMilotic, LevelDelta: 4, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveHypnosis, constants.MoveBodySlam, constants.MoveIceBeam}},
			{Species: constants.SpeciesWobbuffet, LevelDelta: 5, Moves: [4]constants.Move{constants.MoveCounter, constants.MoveMirrorCoat, constants.MoveSafeguard, constants.MoveEncore}},
		},
	},
}

var pikeNPCTable = [25]pikeRoomNPCDef{
	{constants.ObjEventGfxPokefanF, 3, 5, 6},
	{constants.ObjEventGfxNinjaBoy, 13, 32, 37},
	{constants.ObjEventGfxFatMan, 8, 11, 12},
	{constants.ObjEventGfxBugCatcher, 34, 30, 33},
	{constants.ObjEventGfxExpertM, 0, 0, 0},
	{constants.ObjEventGfxOldWoman, 1, 1, 1},
	{constants.ObjEventGfxBlackBelt, 22, 23, 27},
	{constants.ObjEventGfxHiker, 8, 22, 31},
	{constants.ObjEventGfxGirl3, 13, 39, 21},
	{constants.ObjEventGfxWoman2, 2, 4, 17},
	{constants.ObjEventGfxCyclingTriathleteM, 30, 20, 36},
	{constants.ObjEventGfxMan5, 28, 34, 25},
	{constants.ObjEventGfxSchoolKidM, 23, 38, 26},
	{constants.ObjEventGfxFisherman, 23, 30, 11},
	{constants.ObjEventGfxLass, 15, 19, 14},
	{constants.ObjEventGfxManiac, 2, 29, 26},
	{constants.ObjEventGfxRunningTriathleteM, 37, 12, 32},
	{constants.ObjEventGfxMan3, 24, 23, 38},
	{constants.ObjEventGfxWoman3, 5, 22, 4},
	{constants.ObjEventGfxLittleBoy, 41, 37, 35},
	{constants.ObjEventGfxTuberF, 39, 14, 13},
	{constants.ObjEventGfxGentleman, 10, 7, 9},
	{constants.ObjEventGfxLittleGirl, 40, 20, 16},
	{constants.ObjEventGfxRunningTriathleteF, 18, 13, 21},
	{constants.ObjEventGfxMan1, 22, 31, 27},
}

var pikeRoomTypeHints = [constants.NumPikeRoomTypes]constants.PikeHint{
	constants.PikeRoomSingleBattle: constants.PikeHintPeople,
	constants.PikeRoomHealFull:     constants.PikeHintPeople,
	constants.PikeRoomNPC:          constants.PikeHintWhispering,
	constants.PikeRoomStatus:       constants.PikeHintNostalgia,
	constants.PikeRoomHealPart:     constants.PikeHintNostalgia,
	constants.PikeRoomWildMons:     constants.PikeHintPokemon,
	constants.PikeRoomHardBattle:   constants.PikeHintPokemon,
	constants.PikeRoomDoubleBattle: constants.PikeHintWhispering,
	constants.PikeRoomBrain:        constants.PikeHintBrain,
}

var pikeNumMonsToHealBeforeQueen = [6][3]uint8{
	{2, 1, 0},
	{2, 0, 1},
	{1, 2, 0},
	{1, 0, 2},
	{0, 2, 1},
	{0, 1, 2},
}

var pikeWinStreakFlags = [constants.FrontierLvlModeCount]constants.FrontierStreakFlag{
	constants.FrontierLvl50:   constants.StreakPike50,
	constants.FrontierLvlOpen: constants.StreakPikeOpen,
}

// CallBattlePikeFunction despacha todas las subfunciones BATTLE_PIKE_FUNC_*
// (PBH: CallBattlePikeFunction en src/battle_pike.c:559-562).
func (m *FrontierManager) CallBattlePikeFunction(fn constants.BattlePikeFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6, arg7 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
		arg7 = ws.SpecialVar0x8007
	}

	switch fn {
	case constants.BattlePikeFuncSetRoomType:
		m.State.Pike.RoomType = m.GetNextPikeRoomType(uint8(arg7))
	case constants.BattlePikeFuncGetData:
		m.getBattlePikeData(constants.PikeData(arg5))
	case constants.BattlePikeFuncSetData:
		m.setBattlePikeData(constants.PikeData(arg5), arg6)
	case constants.BattlePikeFuncIsFinalRoom:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(m.State.CurChallengeBattleNum > constants.NumPikeRooms)
		}
	case constants.BattlePikeFuncSetRoomObjects:
		m.setupPikeRoomObjectEvents()
	case constants.BattlePikeFuncGetRoomType:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.State.Pike.RoomType)
		}
	case constants.BattlePikeFuncSetInWildMonRoom:
		m.State.Pike.InWildMonRoom = true
	case constants.BattlePikeFuncClearInWildMonRoom:
		m.State.Pike.InWildMonRoom = false
	case constants.BattlePikeFuncSave:
		m.ClearEnemyPartyAfterChallenge()
		m.State.ChallengeStatus = constants.ChallengeStatus(arg5)
		if ws != nil {
			ws.VarSet(constants.VarTempChallengeStatus, 0)
		}
		m.State.ChallengePaused = true
		m.SaveGameFrontier()
	case constants.BattlePikeFuncDummy1, constants.BattlePikeFuncDummy2:
	case constants.BattlePikeFuncGetRoomStatus:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.GetPikeRoomInflictedStatus())
		}
	case constants.BattlePikeFuncGetRoomStatusMon:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.State.Pike.StatusMon)
		}
	case constants.BattlePikeFuncHealOneTwoMons:
		toHeal := uint8((m.rng().Random() % 2) + 1)
		m.TryHealPikeMons(toHeal)
		if ws != nil {
			ws.SpecialVarResult = uint16(toHeal)
		}
	case constants.BattlePikeFuncBufferNPCMsg:
		m.State.LastBufferedText = "pike_npc"
	case constants.BattlePikeFuncStatusScreenFlash:
		// Flash visual de pantalla GBA descartado en servidor.
	case constants.BattlePikeFuncIsIn:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(m.InBattlePike())
		}
	case constants.BattlePikeFuncSetHintRoom:
		isBrain := m.SetPikeHintedRoom()
		if ws != nil {
			ws.SpecialVarResult = boolToU16(isBrain)
		}
	case constants.BattlePikeFuncGetHintRoomID:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.State.PikeHintedRoomIndex)
		}
	case constants.BattlePikeFuncGetRoomTypeHint:
		if ws != nil && m.State.PikeHintedRoomType < constants.NumPikeRoomTypes {
			ws.SpecialVarResult = uint16(pikeRoomTypeHints[m.State.PikeHintedRoomType])
		}
	case constants.BattlePikeFuncClearTrainerIDs:
		for i := 0; i < constants.NumPikeRooms; i++ {
			m.State.TrainerIDs[i] = 0xFFFF
		}
	case constants.BattlePikeFuncGetTrainerIntro:
		if arg5 == 0 && m.State.OpponentA < FrontierTrainersCount {
			m.CopyFrontierTrainerText(constants.FrontierBeforeText, m.State.OpponentA)
		} else if arg5 == 1 && m.State.OpponentB < FrontierTrainersCount {
			m.CopyFrontierTrainerText(constants.FrontierBeforeText, m.State.OpponentB)
		}
	case constants.BattlePikeFuncGetQueenFightType:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.GetPikeQueenFightType(0))
		}
	case constants.BattlePikeFuncHealMonsBeforeQueen:
		idx := m.State.PikeHintedRoomIndex
		if int(idx) >= len(pikeNumMonsToHealBeforeQueen) {
			idx = 0
		}
		door := arg7
		if int(door) >= 3 {
			door = 0
		}
		toHeal := pikeNumMonsToHealBeforeQueen[idx][door]
		m.TryHealPikeMons(toHeal)
		if ws != nil {
			ws.SpecialVarResult = uint16(toHeal)
		}
	case constants.BattlePikeFuncSetHealRoomsDisabled:
		m.State.PikeHealingDisabled = arg5 != 0
		m.State.Pike.HealingRoomsDisabled = arg5 != 0
	case constants.BattlePikeFuncIsPartyFullHealth:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(m.IsPikePartyFullHealed())
		}
	case constants.BattlePikeFuncSaveHeldItems:
		m.SavePikeHeldItems()
	case constants.BattlePikeFuncResetHeldItems:
		m.RestorePikeHeldItems()
	case constants.BattlePikeFuncInit:
		m.InitPikeChallenge()
	}
}

// InitPikeChallenge inicializa el desafío en la Sierpe Batalla (PBH: InitPikeChallenge en src/battle_pike.c:1602-1615).
func (m *FrontierManager) InitPikeChallenge() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	m.State.ChallengeStatus = 0
	m.State.CurChallengeBattleNum = 0
	m.State.ChallengePaused = false
	if lvl < constants.FrontierLvlModeCount && (m.State.WinStreakActiveFlags&pikeWinStreakFlags[lvl]) == 0 {
		m.State.PikeWinStreaks[lvl] = 0
	}
	m.State.OpponentA = 0
	m.State.BattleOutcome = 0
}

func (m *FrontierManager) getBattlePikeData(field constants.PikeData) {
	ws := m.ws()
	if ws == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	switch field {
	case constants.PikeDataPrize:
		ws.SpecialVarResult = uint16(m.State.PikePrize)
	case constants.PikeDataWinStreak:
		if lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = m.State.PikeWinStreaks[lvl]
		}
	case constants.PikeDataRecordStreak:
		if lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = m.State.PikeRecordStreaks[lvl]
		}
	case constants.PikeDataTotalStreaks:
		if lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = m.State.PikeTotalStreaks[lvl]
		}
	case constants.PikeDataWinStreakActive:
		if lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = uint16(m.State.WinStreakActiveFlags & pikeWinStreakFlags[lvl])
		}
	}
}

func (m *FrontierManager) setBattlePikeData(field constants.PikeData, val uint16) {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	switch field {
	case constants.PikeDataPrize:
		m.State.PikePrize = constants.Item(val)
	case constants.PikeDataWinStreak:
		if lvl < constants.FrontierLvlModeCount && val <= constants.MaxStreak {
			m.State.PikeWinStreaks[lvl] = val
		}
	case constants.PikeDataRecordStreak:
		if lvl < constants.FrontierLvlModeCount && val <= constants.MaxStreak && m.State.PikeRecordStreaks[lvl] < val {
			m.State.PikeRecordStreaks[lvl] = val
		}
	case constants.PikeDataTotalStreaks:
		if lvl < constants.FrontierLvlModeCount && val <= constants.MaxStreak {
			m.State.PikeTotalStreaks[lvl] = val
		}
	case constants.PikeDataWinStreakActive:
		if lvl < constants.FrontierLvlModeCount {
			if val != 0 {
				m.State.WinStreakActiveFlags |= pikeWinStreakFlags[lvl]
			} else {
				m.State.WinStreakActiveFlags &^= pikeWinStreakFlags[lvl]
			}
		}
	}
}

func (m *FrontierManager) setupPikeRoomObjectEvents() {
	ws := m.ws()
	if ws != nil {
		ws.VarSet(constants.VarObjGFXID0, uint16(constants.ObjEventGfxLinkReceptionist))
		ws.VarSet(constants.VarObjGFXID1, uint16(constants.ObjEventGfxDusclops))
	}
	setGfx1, setGfx2 := true, false
	var gfx1, gfx2 constants.ObjEventGfx

	switch m.State.Pike.RoomType {
	case constants.PikeRoomSingleBattle:
		m.preparePikeOneTrainer(false)
		setGfx1 = false
	case constants.PikeRoomHealFull:
		gfx1 = constants.ObjEventGfxLinkReceptionist
	case constants.PikeRoomNPC:
		m.State.Pike.NpcID = uint8(m.rng().Random() % uint16(len(pikeNPCTable)))
		gfx1 = pikeNPCTable[m.State.Pike.NpcID].GraphicsID
	case constants.PikeRoomStatus:
		gfx1 = constants.ObjEventGfxGentleman
		if m.State.Pike.StatusMon == constants.PikeStatusMonDusclops {
			gfx2 = constants.ObjEventGfxDusclops
		} else {
			gfx2 = constants.ObjEventGfxKirlia
		}
		setGfx2 = true
	case constants.PikeRoomHealPart:
		gfx1 = constants.ObjEventGfxGentleman
	case constants.PikeRoomWildMons:
		setGfx1 = false
	case constants.PikeRoomHardBattle:
		m.preparePikeOneTrainer(true)
		gfx2 = constants.ObjEventGfxLinkReceptionist
		setGfx1 = false
		setGfx2 = true
	case constants.PikeRoomDoubleBattle:
		m.preparePikeTwoTrainers()
		setGfx1 = false
	case constants.PikeRoomBrain:
		m.SetFrontierBrainObjEventGfx(constants.FrontierFacilityPike)
		gfx2 = constants.ObjEventGfxLinkReceptionist
		setGfx1 = false
		setGfx2 = true
	default:
		return
	}

	if ws != nil {
		if setGfx1 {
			ws.VarSet(constants.VarObjGFXID0, uint16(gfx1))
		}
		if setGfx2 {
			ws.VarSet(constants.VarObjGFXID1, uint16(gfx2))
		}
	}
}

// GetPikeRoomInflictedStatus convierte StatusFlags al enum PIKE_STATUS_* (PBH: GetRoomInflictedStatus).
func (m *FrontierManager) GetPikeRoomInflictedStatus() constants.PikeStatus {
	switch m.State.Pike.StatusFlags {
	case constants.Status1Freeze, constants.Status1Frostbite:
		return constants.PikeStatusFreeze
	case constants.Status1Burn:
		return constants.PikeStatusBurn
	case constants.Status1ToxicPoison:
		return constants.PikeStatusToxic
	case constants.Status1Paralysis:
		return constants.PikeStatusParalysis
	case constants.Status1Sleep:
		return constants.PikeStatusSleep
	default:
		return constants.PikeStatusToxic
	}
}

// SetPikeHintedRoom elige la sala pista y su puerta (PBH: SetHintedRoom en src/battle_pike.c:1304-1344).
func (m *FrontierManager) SetPikeHintedRoom() bool {
	if m == nil || m.State == nil {
		return false
	}
	if m.GetPikeQueenFightType(1) != constants.FrontierBrainNotReady {
		m.State.PikeHintedRoomIndex = uint8(m.rng().Random() % 6)
		m.State.PikeHintedRoomType = constants.PikeRoomBrain
		m.State.Pike.HintedRoomIndex = m.State.PikeHintedRoomIndex
		m.State.Pike.HintedRoomType = constants.PikeRoomBrain
		return true
	}

	m.State.PikeHintedRoomIndex = uint8(m.rng().Random() % 3)
	var candidates []constants.PikeRoomType
	for r := constants.PikeRoomType(0); r < constants.NumPikeRoomTypes-1; r++ {
		if m.State.PikeHealingDisabled && (r == constants.PikeRoomHealFull || r == constants.PikeRoomHealPart) {
			continue
		}
		candidates = append(candidates, r)
	}
	chosen := candidates[int(m.rng().Random())%len(candidates)]
	if chosen == constants.PikeRoomStatus && !m.pikeAtLeastOneHealthyMon() {
		chosen = constants.PikeRoomNPC
	}
	if chosen == constants.PikeRoomDoubleBattle && !m.pikeAtLeastTwoAliveMons() {
		chosen = constants.PikeRoomNPC
	}
	m.State.PikeHintedRoomType = chosen
	m.State.Pike.HintedRoomIndex = m.State.PikeHintedRoomIndex
	m.State.Pike.HintedRoomType = chosen
	return false
}

// GetNextPikeRoomType resuelve el tipo de sala al cruzar la puerta doorChoice (0..2)
// (PBH: GetNextRoomType en src/battle_pike.c:1007-1081).
func (m *FrontierManager) GetNextPikeRoomType(doorChoice uint8) constants.PikeRoomType {
	if m == nil || m.State == nil {
		return constants.PikeRoomNPC
	}
	if m.State.PikeHintedRoomType == constants.PikeRoomBrain {
		return constants.PikeRoomBrain
	}
	if doorChoice == m.State.PikeHintedRoomIndex {
		if m.State.PikeHintedRoomType == constants.PikeRoomStatus {
			m.tryInflictPikeRandomStatus()
		}
		return m.State.PikeHintedRoomType
	}

	var disabled [constants.NumPikeRoomTypes - 1]bool
	hint := pikeRoomTypeHints[m.State.PikeHintedRoomType]
	for i := constants.PikeRoomType(0); i < constants.NumPikeRoomTypes-1; i++ {
		if pikeRoomTypeHints[i] == hint {
			disabled[i] = true
		}
	}
	if !m.pikeAtLeastTwoAliveMons() {
		disabled[constants.PikeRoomDoubleBattle] = true
	}
	if !m.pikeAtLeastOneHealthyMon() {
		disabled[constants.PikeRoomStatus] = true
	}
	if m.State.PikeHealingDisabled {
		disabled[constants.PikeRoomHealFull] = true
		disabled[constants.PikeRoomHealPart] = true
	}

	var candidates []constants.PikeRoomType
	for i := constants.PikeRoomType(0); i < constants.NumPikeRoomTypes-1; i++ {
		if !disabled[i] {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		return constants.PikeRoomNPC
	}
	next := candidates[int(m.rng().Random())%len(candidates)]
	if next == constants.PikeRoomStatus {
		m.tryInflictPikeRandomStatus()
	}
	return next
}

func (m *FrontierManager) tryInflictPikeRandomStatus() bool {
	if m.Session == nil || m.Session.Party == nil {
		return false
	}
	snap := m.snapshot()
	cfg := m.battleCfg()

	indices := [constants.FrontierPartySize]int{0, 1, 2}
	for i := len(indices) - 1; i > 0; i-- {
		j := int(m.rng().Random()) % (i + 1)
		indices[i], indices[j] = indices[j], indices[i]
	}

	count := 3
	if m.State.CurChallengeBattleNum <= 4 {
		count = 1
	} else if m.State.CurChallengeBattleNum <= 9 {
		count = 2
	}

	var prevStatus constants.Status1
	for guard := 0; guard < 1000; guard++ {
		r := m.rng().Random() % 100
		var st constants.Status1
		switch {
		case r < 35:
			st = constants.Status1ToxicPoison
		case r < 60:
			if cfg.UseFrostbite {
				st = constants.Status1Frostbite
			} else {
				st = constants.Status1Freeze
			}
		case r < 80:
			st = constants.Status1Paralysis
		case r < 90:
			st = constants.Status1Sleep
		default:
			st = constants.Status1Burn
		}
		m.State.Pike.StatusFlags = st
		if prevStatus == st {
			continue
		}
		prevStatus = st
		j := 0
		chosen := false
		for i := 0; i < constants.FrontierPartySize && i < len(m.Session.Party.Mons); i++ {
			mon := &m.Session.Party.Mons[indices[i]]
			if mon.Status == 0 && mon.HP != 0 {
				j++
				if !pikeTypePreventsStatus(snap, cfg, mon.Box.Species, st) {
					chosen = true
					break
				}
			}
			if j == count {
				break
			}
		}
		if j == 0 {
			return false
		}
		if chosen {
			break
		}
	}

	switch m.State.Pike.StatusFlags {
	case constants.Status1Freeze, constants.Status1Frostbite:
		m.State.Pike.StatusMon = constants.PikeStatusMonDusclops
	case constants.Status1Burn:
		if m.rng().Random()%2 != 0 {
			m.State.Pike.StatusMon = constants.PikeStatusMonDusclops
		} else {
			m.State.Pike.StatusMon = constants.PikeStatusMonKirlia
		}
	default:
		m.State.Pike.StatusMon = constants.PikeStatusMonKirlia
	}

	j := 0
	for i := 0; i < constants.FrontierPartySize && i < len(m.Session.Party.Mons); i++ {
		mon := &m.Session.Party.Mons[indices[i]]
		if mon.Status == 0 && mon.HP != 0 {
			j++
			if !pikeAbilityPreventsStatus(snap, mon, m.State.Pike.StatusFlags) &&
				!pikeTypePreventsStatus(snap, cfg, mon.Box.Species, m.State.Pike.StatusFlags) {
				mon.Status = m.State.Pike.StatusFlags
			}
		}
		if j == count {
			break
		}
	}
	return true
}

func pikeAbilityPreventsStatus(snap *catalog.CatalogSnapshot, mon *entity.Pokemon, status constants.Status1) bool {
	if snap == nil || mon == nil {
		return false
	}
	ab := speciesInfo(snap, mon.Box.Species).Abilities[mon.Box.AbilityNum%3]
	if ab == constants.AbilityComatose {
		return true
	}
	switch status {
	case constants.Status1Freeze, constants.Status1Frostbite:
		return ab == constants.AbilityMagmaArmor
	case constants.Status1Burn:
		return ab == constants.AbilityWaterVeil || ab == constants.AbilityWaterBubble
	case constants.Status1Paralysis:
		return ab == constants.AbilityLimber
	case constants.Status1Sleep:
		return ab == constants.AbilityInsomnia || ab == constants.AbilityVitalSpirit
	case constants.Status1ToxicPoison:
		return ab == constants.AbilityImmunity || ab == constants.AbilityPastelVeil
	}
	return false
}

func pikeTypePreventsStatus(snap *catalog.CatalogSnapshot, cfg config.BattleConfig, species constants.SpeciesID, status constants.Status1) bool {
	if snap == nil {
		return false
	}
	sp := speciesInfo(snap, species)
	t0, t1 := sp.Types[0], sp.Types[1]
	switch status {
	case constants.Status1ToxicPoison:
		return t0 == constants.TypeSteel || t0 == constants.TypePoison || t1 == constants.TypeSteel || t1 == constants.TypePoison
	case constants.Status1Freeze, constants.Status1Frostbite:
		return t0 == constants.TypeIce || t1 == constants.TypeIce
	case constants.Status1Paralysis:
		if t0 == constants.TypeGround || t1 == constants.TypeGround {
			return true
		}
		if cfg.ParalyzeElectric >= constants.Gen6 && (t0 == constants.TypeElectric || t1 == constants.TypeElectric) {
			return true
		}
	case constants.Status1Burn:
		return t0 == constants.TypeFire || t1 == constants.TypeFire
	}
	return false
}

func (m *FrontierManager) pikeAtLeastOneHealthyMon() bool {
	if m.Session == nil || m.Session.Party == nil {
		return false
	}
	for i := 0; i < constants.FrontierPartySize && i < len(m.Session.Party.Mons); i++ {
		mon := &m.Session.Party.Mons[i]
		if mon.Status == 0 && mon.HP != 0 {
			return true
		}
	}
	return false
}

func (m *FrontierManager) pikeAtLeastTwoAliveMons() bool {
	if m.Session == nil || m.Session.Party == nil {
		return false
	}
	dead := 0
	for i := 0; i < constants.FrontierPartySize && i < len(m.Session.Party.Mons); i++ {
		if m.Session.Party.Mons[i].HP == 0 {
			dead++
		}
	}
	return dead < 2
}

// TryHealPikeMons cura hasta healCount Pokémon dañados en orden aleatorio (PBH: TryHealMons en src/battle_pike.c:1244-1291).
func (m *FrontierManager) TryHealPikeMons(healCount uint8) {
	if healCount == 0 || m.Session == nil || m.Session.Party == nil {
		return
	}
	snap := m.snapshot()
	indices := [constants.FrontierPartySize]int{0, 1, 2}
	for i := len(indices) - 1; i > 0; i-- {
		j := int(m.rng().Random()) % (i + 1)
		indices[i], indices[j] = indices[j], indices[i]
	}

	for _, idx := range indices {
		if idx >= len(m.Session.Party.Mons) {
			continue
		}
		mon := &m.Session.Party.Mons[idx]
		if pikeMonNeedsHeal(snap, mon) {
			pikeHealMon(snap, mon)
			healCount--
			if healCount == 0 {
				break
			}
		}
	}
}

func pikeMonNeedsHeal(snap *catalog.CatalogSnapshot, mon *entity.Pokemon) bool {
	if mon.HP < mon.MaxHP || mon.Status != 0 {
		return true
	}
	for j := 0; j < constants.MaxMonMoves; j++ {
		mv := mon.Box.Moves[j]
		if mv == constants.MoveNone || snap == nil {
			continue
		}
		maxPP := entity.CalculatePPWithBonus(snap, mv, mon.Box.PPBonuses, uint8(j))
		if mon.Box.PP[j] < maxPP {
			return true
		}
	}
	return false
}

func pikeHealMon(snap *catalog.CatalogSnapshot, mon *entity.Pokemon) {
	mon.HP = mon.MaxHP
	mon.Status = 0
	for j := 0; j < constants.MaxMonMoves; j++ {
		mv := mon.Box.Moves[j]
		if mv == constants.MoveNone || snap == nil {
			continue
		}
		mon.Box.PP[j] = entity.CalculatePPWithBonus(snap, mv, mon.Box.PPBonuses, uint8(j))
	}
}

// IsPikePartyFullHealed devuelve true si los 3 Pokémon tienen PS, PP y estado completos (PBH: IsPartyFullHealed).
func (m *FrontierManager) IsPikePartyFullHealed() bool {
	if m.Session == nil || m.Session.Party == nil {
		return true
	}
	snap := m.snapshot()
	for i := 0; i < constants.FrontierPartySize && i < len(m.Session.Party.Mons); i++ {
		if pikeMonNeedsHeal(snap, &m.Session.Party.Mons[i]) {
			return false
		}
	}
	return true
}

// SavePikeHeldItems y RestorePikeHeldItems preservan los objetos equipados en la Sierpe.
func (m *FrontierManager) SavePikeHeldItems() {
	if m == nil || m.State == nil {
		return
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		sel := m.State.SelectedPartyMons[i]
		if sel > 0 && int(sel-1) < len(m.State.SavedPartyBackup.Mons) {
			m.State.PikeHeldItemsBackup[i] = m.State.SavedPartyBackup.Mons[sel-1].Box.HeldItem
		}
	}
}

func (m *FrontierManager) RestorePikeHeldItems() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		sel := m.State.SelectedPartyMons[i]
		if sel > 0 && int(sel-1) < len(m.Session.Party.Mons) {
			m.Session.Party.Mons[sel-1].Box.HeldItem = m.State.PikeHeldItemsBackup[i]
		}
	}
}

func (m *FrontierManager) preparePikeOneTrainer(difficult bool) {
	battleNum := uint8(1)
	if difficult {
		battleNum = constants.FrontierStagesPerChallenge - 1
	}
	lvl := m.State.LvlMode
	challengeNum := uint16(0)
	if lvl < constants.FrontierLvlModeCount {
		challengeNum = m.State.PikeWinStreaks[lvl] / constants.NumPikeRooms
	}
	var trainerID uint16
	for guard := 0; guard < 10000; guard++ {
		trainerID = m.GetRandomScaledFrontierTrainerID(uint8(challengeNum), battleNum)
		dup := false
		for i := 0; i+1 < int(m.State.CurChallengeBattleNum) && i < len(m.State.TrainerIDs); i++ {
			if m.State.TrainerIDs[i] == trainerID {
				dup = true
				break
			}
		}
		if !dup {
			break
		}
	}
	m.State.OpponentA = trainerID
	m.State.InTentMode = false
	m.SetBattleFacilityTrainerGfxID(trainerID, 0)
	if m.State.CurChallengeBattleNum > 0 && m.State.CurChallengeBattleNum < constants.NumPikeRooms {
		m.State.TrainerIDs[m.State.CurChallengeBattleNum-1] = trainerID
	}
}

func (m *FrontierManager) preparePikeTwoTrainers() {
	lvl := m.State.LvlMode
	challengeNum := uint16(0)
	if lvl < constants.FrontierLvlModeCount {
		challengeNum = m.State.PikeWinStreaks[lvl] / constants.NumPikeRooms
	}
	m.State.InTentMode = false

	var trA uint16
	for guard := 0; guard < 10000; guard++ {
		trA = m.GetRandomScaledFrontierTrainerID(uint8(challengeNum), 1)
		dup := false
		for i := 0; i+1 < int(m.State.CurChallengeBattleNum) && i < len(m.State.TrainerIDs); i++ {
			if m.State.TrainerIDs[i] == trA {
				dup = true
				break
			}
		}
		if !dup {
			break
		}
	}
	m.State.OpponentA = trA
	m.SetBattleFacilityTrainerGfxID(trA, 0)
	if m.State.CurChallengeBattleNum > 0 && m.State.CurChallengeBattleNum <= constants.NumPikeRooms {
		m.State.TrainerIDs[m.State.CurChallengeBattleNum-1] = trA
	}

	var trB uint16
	for guard := 0; guard < 10000; guard++ {
		trB = m.GetRandomScaledFrontierTrainerID(uint8(challengeNum), 1)
		dup := false
		for i := 0; i < int(m.State.CurChallengeBattleNum) && i < len(m.State.TrainerIDs); i++ {
			if m.State.TrainerIDs[i] == trB {
				dup = true
				break
			}
		}
		if !dup {
			break
		}
	}
	m.State.OpponentB = trB
	m.State.Pike.TrainerB = trB
	m.SetBattleFacilityTrainerGfxID(trB, 1)
	if m.State.CurChallengeBattleNum >= 2 && m.State.CurChallengeBattleNum < constants.NumPikeRooms {
		m.State.TrainerIDs[m.State.CurChallengeBattleNum-2] = trB
	}
}

// GetPikeQueenFightType determina si Fortunia aparece en la sala actual o siguiente
// (PBH: GetPikeQueenFightType en src/battle_pike.c:1447-1481).
func (m *FrontierManager) GetPikeQueenFightType(nextRoom uint16) constants.FrontierBrainStatus {
	if m == nil || m.State == nil {
		return constants.FrontierBrainNotReady
	}
	lvl := m.State.LvlMode
	if lvl >= constants.FrontierLvlModeCount {
		return constants.FrontierBrainNotReady
	}
	winStreak := m.State.PikeWinStreaks[lvl] + nextRoom
	symbols := m.GetPlayerSymbolCountForFacility(constants.FrontierFacilityPike)
	app := frontierBrainInfoTable[constants.FrontierFacilityPike].StreakAppearances

	switch symbols {
	case 0, 1:
		if winStreak == app[symbols]-app[3] {
			return constants.FrontierBrainStatus(symbols + 1)
		}
	default:
		if winStreak == app[0]-app[3] {
			return constants.FrontierBrainStreak
		}
		if winStreak == app[1]-app[3] ||
			(winStreak > app[1] && (winStreak-app[1]+app[3])%app[2] == 0) {
			return constants.FrontierBrainStreakLong
		}
	}
	return constants.FrontierBrainNotReady
}

// GetBattlePikeWildMonHeaderID selecciona cuál de las 4 tablas salvajes corresponde según racha
// (PBH: GetBattlePikeWildMonHeaderId en src/battle_pike.c:1138-1155).
func (m *FrontierManager) GetBattlePikeWildMonHeaderID() uint8 {
	if m == nil || m.State == nil {
		return 0
	}
	lvl := m.State.LvlMode
	if lvl >= constants.FrontierLvlModeCount {
		return 0
	}
	ws := m.State.PikeWinStreaks[lvl]
	switch {
	case ws <= 20*constants.NumPikeRooms:
		return 0
	case ws <= 40*constants.NumPikeRooms:
		return 1
	case ws <= 60*constants.NumPikeRooms:
		return 2
	default:
		return 3
	}
}

// TryGenerateBattlePikeWildMon configura el Pokémon salvaje generado en la sala salvaje de la Sierpe
// (PBH: TryGenerateBattlePikeWildMon en src/battle_pike.c:1089-1136).
func (m *FrontierManager) TryGenerateBattlePikeWildMon(checkKeenEyeIntimidate bool) bool {
	if m == nil || m.State == nil || m.EnemyParty == nil {
		return false
	}
	snap := m.snapshot()
	if snap == nil {
		return false
	}
	lvlMode := m.State.LvlMode
	if lvlMode >= constants.FrontierLvlModeCount {
		lvlMode = constants.FrontierLvl50
	}
	headerID := m.GetBattlePikeWildMonHeaderID()
	m.State.Pike.WildMonHeaderID = headerID

	enemy := &m.EnemyParty.Mons[0]
	pikeMonID := 2
	if enemy.Box.Species == constants.SpeciesSeviper {
		pikeMonID = 0
	} else if enemy.Box.Species == constants.SpeciesMilotic {
		pikeMonID = 1
	}
	def := pikeWildMons[lvlMode][headerID][pikeMonID]

	var monLevel int
	if lvlMode != constants.FrontierLvl50 {
		monLevel = int(m.GetHighestLevelInPlayerParty())
		if monLevel < constants.FrontierMinLevelOpen {
			monLevel = constants.FrontierMinLevelOpen
		} else {
			monLevel -= int(def.LevelDelta)
			if monLevel < constants.FrontierMinLevelOpen {
				monLevel = constants.FrontierMinLevelOpen
			}
		}
	} else {
		monLevel = constants.FrontierMaxLevel50 - int(def.LevelDelta)
	}

	if checkKeenEyeIntimidate && !m.canEncounterPikeWildMon(uint8(monLevel)) {
		return false
	}

	sp := speciesInfo(snap, def.Species)
	enemy.Box.Species = def.Species
	enemy.Box.Experience = expForLevel(snap, sp.GrowthRate, uint8(monLevel))
	if sp.Abilities[1] != constants.AbilityNone {
		enemy.Box.AbilityNum = uint8(m.rng().Random() % 2)
	} else {
		enemy.Box.AbilityNum = 0
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		entity.SetMonMoveSlot(enemy, snap, def.Moves[i], uint8(i))
	}
	entity.CalculateMonStats(enemy, snap, m.battleCfg())
	return true
}

func (m *FrontierManager) canEncounterPikeWildMon(enemyLevel uint8) bool {
	if m.Session == nil || m.Session.Party == nil {
		return true
	}
	lead := &m.Session.Party.Mons[0]
	if lead.Box.IsEgg {
		return true
	}
	snap := m.snapshot()
	if snap == nil {
		return true
	}
	ab := speciesInfo(snap, lead.Box.Species).Abilities[lead.Box.AbilityNum%3]
	if ab == constants.AbilityKeenEye || ab == constants.AbilityIntimidate {
		if lead.Level > 5 && enemyLevel <= lead.Level-5 && m.rng().Random()%2 == 0 {
			return false
		}
	}
	return true
}

// InBattlePike indica si el jugador se encuentra en un mapa activo de la Sierpe Batalla
// (PBH: InBattlePike en src/battle_pike.c:1298-1302).
func (m *FrontierManager) InBattlePike() bool {
	layout := m.currentMapLayoutID()
	return layout == constants.LayoutBattleFrontierBattlePikeThreePathRoom ||
		layout == constants.LayoutBattleFrontierBattlePikeRoomNormal ||
		layout == constants.LayoutBattleFrontierBattlePikeRoomWildMons
}
