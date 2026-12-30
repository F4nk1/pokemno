// PBH Ref: include/battle_pyramid.h, src/battle_pyramid.c
// Pirámide Batalla: 7 pisos oscuros por ronda, 16 plantillas de distribución en cuadrícula 4x4,
// semillas deterministas (pyramidRandoms + LocalRandom), objetos del suelo/Recogida por ronda,
// radio de luz, pistas de salida/objetos/entrenadores, encuentros salvajes Lv50/Open (y modo
// aleatorio por requisitos), respaldo y pausa de desafío.
// Corrección PBH aplicada (#ifdef UBFIX en src/battle_pyramid.c:1624): usar
// State.LvlMode en lugar del nivel del Pokémon al verificar pyramidWinStreaks >= 140.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const pyramidNumLayoutOffsets = 8

type pyramidFloorTemplate struct {
	NumItems         uint8
	NumTrainers      uint8
	ItemPositions    constants.PyramidObjPositions
	TrainerPositions constants.PyramidObjPositions
	RunMultiplier    uint8
	LayoutOffsets    [pyramidNumLayoutOffsets]uint8
}

// 16 plantillas de pisos de la Pirámide (PBH: sPyramidFloorTemplates en src/battle_pyramid.c:107-237).
var pyramidFloorTemplates = [16]pyramidFloorTemplate{
	{7, 3, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 128, [8]uint8{0, 0, 1, 1, 2, 2, 3, 3}},
	{6, 3, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 128, [8]uint8{1, 1, 2, 2, 3, 3, 4, 4}},
	{5, 3, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 120, [8]uint8{2, 2, 3, 3, 4, 4, 5, 5}},
	{4, 4, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 120, [8]uint8{3, 3, 4, 4, 5, 5, 6, 6}},
	{4, 4, constants.ObjPositionsUniform, constants.ObjPositionsInAndNearEntrance, 112, [8]uint8{4, 4, 5, 5, 6, 6, 7, 7}},
	{3, 5, constants.ObjPositionsUniform, constants.ObjPositionsInAndNearExit, 112, [8]uint8{5, 6, 7, 8, 9, 10, 11, 12}},
	{3, 5, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 104, [8]uint8{6, 7, 8, 9, 10, 11, 12, 13}},
	{2, 4, constants.ObjPositionsUniform, constants.ObjPositionsInAndNearEntrance, 104, [8]uint8{7, 8, 9, 10, 11, 12, 13, 14}},
	{4, 5, constants.ObjPositionsUniform, constants.ObjPositionsInAndNearExit, 96, [8]uint8{8, 9, 10, 11, 12, 13, 14, 15}},
	{3, 6, constants.ObjPositionsUniform, constants.ObjPositionsNearExit, 96, [8]uint8{8, 9, 10, 11, 12, 13, 14, 15}},
	{2, 3, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 88, [8]uint8{12, 13, 14, 12, 13, 14, 12, 13}},
	{4, 5, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 88, [8]uint8{11, 11, 11, 11, 11, 11, 11, 11}},
	{3, 7, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 80, [8]uint8{12, 12, 12, 12, 12, 12, 12, 12}},
	{2, 4, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 80, [8]uint8{13, 13, 13, 13, 13, 13, 13, 13}},
	{3, 6, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 80, [8]uint8{14, 14, 14, 14, 14, 14, 14, 14}},
	{3, 8, constants.ObjPositionsUniform, constants.ObjPositionsUniform, 80, [8]uint8{15, 15, 15, 15, 15, 15, 15, 15}},
}

var pyramidFloorTemplateOptions = [][2]uint8{
	// Piso 0
	{40, 0}, {70, 1}, {90, 2}, {100, 3},
	// Piso 1
	{35, 1}, {55, 2}, {75, 3}, {90, 4}, {100, 10},
	// Piso 2
	{35, 2}, {55, 3}, {75, 4}, {90, 5}, {100, 11},
	// Piso 3
	{35, 3}, {55, 4}, {75, 5}, {90, 6}, {100, 12},
	// Piso 4
	{35, 4}, {55, 5}, {75, 6}, {90, 7}, {100, 13},
	// Piso 5
	{35, 5}, {55, 6}, {75, 7}, {90, 8}, {100, 14},
	// Piso 6
	{35, 6}, {55, 7}, {75, 8}, {90, 9}, {100, 15},
}

var pyramidFloorTemplateOffsets = [constants.FrontierStagesPerChallenge]int{0, 4, 9, 14, 19, 24, 29}

// Objetos recogibles de la Pirámide por ronda (20 rondas x 10 ranuras; PBH: sPickupItemsLvl50/Open en src/battle_pyramid.c:285-333).
var pyramidPickupItems = [constants.TotalPyramidRounds][constants.PickupItemsPerRound]constants.Item{
	{constants.ItemHyperPotion, constants.ItemFluffyTail, constants.ItemCheriBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemBrightPowder, constants.ItemShellBell, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemDireHit, constants.ItemPechaBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemLeftovers, constants.ItemChoiceBand, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemXAttack, constants.ItemRawstBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemScopeLens, constants.ItemFocusBand, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemXDefense, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemQuickClaw, constants.ItemKingsRock, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemXSpeed, constants.ItemChestoBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemBrightPowder, constants.ItemShellBell, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemXAccuracy, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemLeftovers, constants.ItemChoiceBand, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemXSpAtk, constants.ItemLumBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemScopeLens, constants.ItemFocusBand, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemGuardSpec, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemQuickClaw, constants.ItemKingsRock, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemFluffyTail, constants.ItemLumBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemBrightPowder, constants.ItemShellBell, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemDireHit, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemLeftovers, constants.ItemChoiceBand, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemXAttack, constants.ItemLumBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemScopeLens, constants.ItemFocusBand, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemXDefense, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemQuickClaw, constants.ItemKingsRock, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemXSpeed, constants.ItemLumBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemBrightPowder, constants.ItemShellBell, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemXAccuracy, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemLeftovers, constants.ItemChoiceBand, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemXSpAtk, constants.ItemLumBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemScopeLens, constants.ItemFocusBand, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemGuardSpec, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemQuickClaw, constants.ItemKingsRock, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemFluffyTail, constants.ItemLumBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemBrightPowder, constants.ItemShellBell, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemDireHit, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemLeftovers, constants.ItemChoiceBand, constants.ItemFullRestore, constants.ItemMaxElixir},
	{constants.ItemHyperPotion, constants.ItemXAttack, constants.ItemLumBerry, constants.ItemEther, constants.ItemLumBerry, constants.ItemRevive, constants.ItemScopeLens, constants.ItemFocusBand, constants.ItemMaxRevive, constants.ItemSacredAsh},
	{constants.ItemHyperPotion, constants.ItemXDefense, constants.ItemLumBerry, constants.ItemEther, constants.ItemLeppaBerry, constants.ItemRevive, constants.ItemQuickClaw, constants.ItemKingsRock, constants.ItemFullRestore, constants.ItemMaxElixir},
}

var pyramidPickupItemSlots = [][2]uint8{
	// Piso 0
	{31, 0}, {46, 1}, {61, 2}, {71, 3}, {81, 4}, {91, 5}, {94, 6}, {97, 7}, {100, 8},
	// Piso 1
	{15, 0}, {46, 1}, {61, 2}, {71, 3}, {81, 4}, {91, 5}, {94, 6}, {97, 8}, {100, 9},
	// Piso 2
	{15, 0}, {30, 1}, {61, 2}, {71, 3}, {81, 4}, {91, 5}, {94, 6}, {97, 7}, {100, 8},
	// Piso 3
	{28, 0}, {43, 1}, {58, 2}, {68, 3}, {78, 4}, {88, 5}, {92, 7}, {96, 8}, {100, 9},
	// Piso 4
	{15, 0}, {43, 1}, {58, 2}, {68, 3}, {78, 4}, {88, 5}, {92, 6}, {96, 7}, {100, 9},
	// Piso 5
	{15, 0}, {30, 1}, {58, 2}, {68, 3}, {78, 4}, {88, 5}, {92, 6}, {96, 7}, {100, 8},
	// Piso 6
	{28, 0}, {43, 1}, {58, 2}, {68, 3}, {78, 4}, {88, 5}, {92, 6}, {96, 8}, {100, 9},
}

var pyramidPickupItemOffsets = [constants.FrontierStagesPerChallenge]int{0, 9, 18, 27, 36, 45, 54}
var pyramidPickupPercentages = [constants.PickupItemsPerRound]int{30, 40, 50, 60, 70, 80, 85, 90, 95, 100}

var pyramidShortStreakRewards = []constants.Item{
	constants.ItemHPUp, constants.ItemProtein, constants.ItemIron,
	constants.ItemCalcium, constants.ItemCarbos, constants.ItemZinc,
}
var pyramidLongStreakRewards = []constants.Item{
	constants.ItemBrightPowder, constants.ItemWhiteHerb, constants.ItemQuickClaw,
	constants.ItemLeftovers, constants.ItemMentalHerb, constants.ItemKingsRock,
	constants.ItemFocusBand, constants.ItemScopeLens, constants.ItemChoiceBand,
}

var pyramidHintTextTypes = [constants.MaxPyramidTrainers]constants.PyramidHint{
	constants.HintExitShortRemainingTrainers,
	constants.HintExitShortRemainingItems,
	constants.HintExitMediumRemainingTrainers,
	constants.HintExitMediumRemainingItems,
	constants.HintExitFarRemainingTrainers,
	constants.HintExitFarRemainingItems,
	constants.HintExitShortRemainingTrainers,
	constants.HintExitShortRemainingItems,
}

// CallBattlePyramidFunction despacha todas las subfunciones BATTLE_PYRAMID_FUNC_*
// (PBH: CallBattlePyramidFunction en src/battle_pyramid.c:845-848).
func (m *FrontierManager) CallBattlePyramidFunction(fn constants.BattlePyramidFunc) {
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
	case constants.BattlePyramidFuncInit:
		m.InitPyramidChallenge()
	case constants.BattlePyramidFuncGetData:
		m.getBattlePyramidData(constants.PyramidData(arg5))
	case constants.BattlePyramidFuncSetData:
		m.setBattlePyramidData(constants.PyramidData(arg5), arg6)
	case constants.BattlePyramidFuncSave:
		m.ClearEnemyPartyAfterChallenge()
		m.State.ChallengeStatus = constants.ChallengeStatus(arg5)
		if ws != nil {
			ws.VarSet(constants.VarTempChallengeStatus, 0)
		}
		m.State.ChallengePaused = true
		m.SaveGameFrontier()
	case constants.BattlePyramidFuncSetPrize:
		lvl := m.State.LvlMode
		if lvl < constants.FrontierLvlModeCount && m.State.PyramidWinStreaks[lvl] > 41 {
			m.State.PyramidPrize = pyramidLongStreakRewards[int(m.rng().Random())%len(pyramidLongStreakRewards)]
		} else {
			m.State.PyramidPrize = pyramidShortStreakRewards[int(m.rng().Random())%len(pyramidShortStreakRewards)]
		}
	case constants.BattlePyramidFuncGivePrize:
		if ws != nil {
			if m.Session != nil && m.Session.Bag != nil && m.Session.Bag.AddItem(m.State.PyramidPrize, 1, m.bagCtx()) {
				m.State.PyramidPrize = constants.ItemNone
				ws.SpecialVarResult = 1
			} else {
				ws.SpecialVarResult = 0
			}
		}
	case constants.BattlePyramidFuncSeedFloor:
		m.SeedPyramidFloor()
	case constants.BattlePyramidFuncSetItem:
		lastTalked := uint8(1)
		if ws != nil && ws.SpecialVarLastTalked > 0 {
			lastTalked = uint8(ws.SpecialVarLastTalked)
		}
		item := m.GetPyramidFloorItem(lastTalked)
		if ws != nil {
			ws.SpecialVar0x8000 = uint16(item)
			ws.SpecialVar0x8001 = 1
		}
	case constants.BattlePyramidFuncHideItem:
		if ws != nil {
			m.HidePyramidItem(uint8(ws.SpecialVarLastTalked))
		}
	case constants.BattlePyramidFuncSetTrainers:
		m.State.InTentMode = false
	case constants.BattlePyramidFuncShowHintText:
		localID := uint8(1)
		if ws != nil && ws.SpecialVarLastTalked > 0 {
			localID = uint8(ws.SpecialVarLastTalked)
		}
		hintType, value := m.GetPyramidPostBattleHint(localID)
		if ws != nil {
			ws.SpecialVarResult = uint16(hintType)<<8 | uint16(value)
		}
	case constants.BattlePyramidFuncUpdateStreak:
		m.UpdatePyramidWinStreak()
	case constants.BattlePyramidFuncCurrentLocation:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.CurrentBattlePyramidLocation())
		}
	case constants.BattlePyramidFuncUpdateLight:
		m.UpdatePyramidLightRadius(constants.PyramidLightAction(arg6), uint8(arg5))
	case constants.BattlePyramidFuncClearHeldItems:
		m.ClearPyramidPartyHeldItems()
	case constants.BattlePyramidFuncSetFloorPalette, constants.BattlePyramidFuncStartMenu:
		// Paleta y menú de pausa GBA descartados en servidor.
	case constants.BattlePyramidFuncRestoreParty:
		m.RestorePyramidPlayerParty()
	}
}

// InitPyramidChallenge inicia el desafío de la Pirámide Batalla (PBH: InitPyramidChallenge en src/battle_pyramid.c:850-871).
func (m *FrontierManager) InitPyramidChallenge() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	m.State.ChallengeStatus = 0
	m.State.CurChallengeBattleNum = 0
	m.State.ChallengePaused = false
	var active bool
	if lvl != constants.FrontierLvl50 {
		active = (m.State.WinStreakActiveFlags & constants.StreakPyramidOpen) != 0
	} else {
		active = (m.State.WinStreakActiveFlags & constants.StreakPyramid50) != 0
	}
	if !active && lvl < constants.FrontierLvlModeCount {
		m.State.PyramidWinStreaks[lvl] = 0
		m.InitPyramidBagItems(lvl)
	}
	m.State.OpponentA = 0
	m.State.BattleOutcome = 0
}

func (m *FrontierManager) getBattlePyramidData(field constants.PyramidData) {
	ws := m.ws()
	if ws == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	switch field {
	case constants.PyramidDataPrize:
		ws.SpecialVarResult = uint16(m.State.PyramidPrize)
	case constants.PyramidDataWinStreak:
		if lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = m.State.PyramidWinStreaks[lvl]
		}
	case constants.PyramidDataWinStreakActive:
		if lvl != constants.FrontierLvl50 {
			ws.SpecialVarResult = uint16(m.State.WinStreakActiveFlags & constants.StreakPyramidOpen)
		} else {
			ws.SpecialVarResult = uint16(m.State.WinStreakActiveFlags & constants.StreakPyramid50)
		}
	case constants.PyramidDataWinStreak50:
		ws.SpecialVarResult = m.State.PyramidWinStreaks[constants.FrontierLvl50]
	case constants.PyramidDataWinStreakOpen:
		ws.SpecialVarResult = m.State.PyramidWinStreaks[constants.FrontierLvlOpen]
	case constants.PyramidDataWinStreakActive50:
		ws.SpecialVarResult = uint16(m.State.WinStreakActiveFlags & constants.StreakPyramid50)
	case constants.PyramidDataWinStreakActiveOpen:
		ws.SpecialVarResult = uint16(m.State.WinStreakActiveFlags & constants.StreakPyramidOpen)
	}
}

func (m *FrontierManager) setBattlePyramidData(field constants.PyramidData, val uint16) {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	switch field {
	case constants.PyramidDataPrize:
		m.State.PyramidPrize = constants.Item(val)
	case constants.PyramidDataWinStreak:
		if lvl < constants.FrontierLvlModeCount {
			m.State.PyramidWinStreaks[lvl] = val
		}
	case constants.PyramidDataWinStreakActive:
		flag := constants.StreakPyramid50
		if lvl != constants.FrontierLvl50 {
			flag = constants.StreakPyramidOpen
		}
		if val != 0 {
			m.State.WinStreakActiveFlags |= flag
		} else {
			m.State.WinStreakActiveFlags &^= flag
		}
	case constants.PyramidDataTrainerFlags:
		m.State.PyramidTrainerFlags = uint8(val)
	}
}

// SeedPyramidFloor genera nuevas semillas aleatorias del piso y reinicia flags de entrenadores
// (PBH: SeedPyramidFloor en src/battle_pyramid.c:971-979).
func (m *FrontierManager) SeedPyramidFloor() {
	if m == nil || m.State == nil {
		return
	}
	for i := range m.State.PyramidRandoms {
		m.State.PyramidRandoms[i] = m.rng().Random()
	}
	m.State.PyramidTrainerFlags = 0
	m.State.Pyramid.PickedItemsMask = 0
	m.GeneratePyramidFloorMetadata()
}

// GetPyramidFloorTemplateID devuelve el ID de plantilla (0..15) del piso actual
// (PBH: GetPyramidFloorTemplateId en src/battle_pyramid.c:2143-2156).
func (m *FrontierManager) GetPyramidFloorTemplateID() uint8 {
	if m == nil || m.State == nil {
		return 0
	}
	r := uint8(m.State.PyramidRandoms[3] % 100)
	floor := int(m.State.CurChallengeBattleNum)
	if floor >= constants.FrontierStagesPerChallenge {
		floor = constants.FrontierStagesPerChallenge - 1
	}
	for i := pyramidFloorTemplateOffsets[floor]; i < len(pyramidFloorTemplateOptions); i++ {
		if r < pyramidFloorTemplateOptions[i][0] {
			return pyramidFloorTemplateOptions[i][1]
		}
	}
	return 0
}

// GeneratePyramidFloorMetadata calcula plantilla, casillas de entrada/salida, offsets 4x4 y entrenadores/objetos
// (PBH: GetPyramidEntranceAndExitSquareIds + GetPyramidFloorLayoutOffsets + LoadBattlePyramidObjectEventTemplates).
func (m *FrontierManager) GeneratePyramidFloorMetadata() {
	if m == nil || m.State == nil {
		return
	}
	id := m.GetPyramidFloorTemplateID()
	m.State.Pyramid.FloorTemplateID = id

	entrance := uint8(m.State.PyramidRandoms[3] % constants.NumPyramidFloorSquares)
	exit := uint8(m.State.PyramidRandoms[0] % constants.NumPyramidFloorSquares)
	if entrance == exit {
		entrance = uint8((m.State.PyramidRandoms[3] + 1) % constants.NumPyramidFloorSquares)
		exit = uint8((m.State.PyramidRandoms[0] + constants.NumPyramidFloorSquares - 1) % constants.NumPyramidFloorSquares)
	}
	m.State.Pyramid.EntranceSquare = entrance
	m.State.Pyramid.ExitSquare = exit
	m.State.Pyramid.PlayerStartX = int16((entrance%4)*8 + 4)
	m.State.Pyramid.PlayerStartY = int16((entrance/4)*8 + 4)
	m.State.Pyramid.ExitX = int16((exit%4)*8 + 4)
	m.State.Pyramid.ExitY = int16((exit/4)*8 + 4)

	randVal := uint32(m.State.PyramidRandoms[0]) | (uint32(m.State.PyramidRandoms[1]) << 16)
	for i := 0; i < constants.NumPyramidFloorSquares; i++ {
		m.State.Pyramid.LayoutOffsets[i] = pyramidFloorTemplates[id].LayoutOffsets[randVal%pyramidNumLayoutOffsets]
		randVal >>= 3
		if i == 7 {
			randVal = uint32(m.State.PyramidRandoms[2]) | (uint32(m.State.PyramidRandoms[3]) << 16)
			randVal >>= 8
		}
	}

	tmpl := pyramidFloorTemplates[id]
	for i := 0; i < constants.MaxPyramidTrainers; i++ {
		m.State.TrainerIDs[i] = 0xFFFF
	}
	m.State.Pyramid.ObjectCount = 0
	for i := uint8(0); i < tmpl.NumTrainers && int(i) < len(m.State.Pyramid.Objects); i++ {
		trID := m.getUniquePyramidTrainerID(i)
		m.State.TrainerIDs[i] = trID
		sq := (entrance + i + 1) % constants.NumPyramidFloorSquares
		m.State.Pyramid.Objects[m.State.Pyramid.ObjectCount] = PyramidObjectEvent{
			LocalID:    i + 1,
			GraphicsID: m.GetBattleFacilityTrainerGfxID(trID),
			X:          int16((sq%4)*8 + 3),
			Y:          int16((sq/4)*8 + 3),
			IsTrainer:  true,
			TrainerID:  trID,
		}
		m.State.Pyramid.ObjectCount++
	}
	for i := uint8(0); i < tmpl.NumItems && int(m.State.Pyramid.ObjectCount) < len(m.State.Pyramid.Objects); i++ {
		sq := (exit + i + 1) % constants.NumPyramidFloorSquares
		m.State.Pyramid.Objects[m.State.Pyramid.ObjectCount] = PyramidObjectEvent{
			LocalID:    tmpl.NumTrainers + i + 1,
			GraphicsID: constants.ObjEventGfxItemBall,
			X:          int16((sq%4)*8 + 5),
			Y:          int16((sq/4)*8 + 5),
			IsTrainer:  false,
		}
		m.State.Pyramid.ObjectCount++
	}
}

func (m *FrontierManager) getUniquePyramidTrainerID(slot uint8) uint16 {
	lvl := m.State.LvlMode
	challengeNum := uint16(0)
	if lvl < constants.FrontierLvlModeCount {
		challengeNum = m.State.PyramidWinStreaks[lvl] / constants.FrontierStagesPerChallenge
	}
	floor := uint8(m.State.CurChallengeBattleNum)
	if floor == constants.FrontierStagesPerChallenge {
		challengeNum++
	}
	for guard := 0; guard < 10000; guard++ {
		trID := m.GetRandomScaledFrontierTrainerID(uint8(challengeNum), floor)
		dup := false
		for i := uint8(0); i < slot; i++ {
			if m.State.TrainerIDs[i] == trID {
				dup = true
				break
			}
		}
		if !dup {
			return trID
		}
	}
	return 0
}

// GetPyramidFloorItem determina el objeto de la Poké Ball en localID de forma determinista con LocalRandom
// (PBH: SetPickupItem en src/battle_pyramid.c:981-1018).
func (m *FrontierManager) GetPyramidFloorItem(localID uint8) constants.Item {
	if m == nil || m.State == nil {
		return constants.ItemHyperPotion
	}
	lvl := m.State.LvlMode
	floor := int(m.State.CurChallengeBattleNum)
	if floor >= constants.FrontierStagesPerChallenge {
		floor = constants.FrontierStagesPerChallenge - 1
	}
	round := 0
	if lvl < constants.FrontierLvlModeCount {
		round = int((m.State.PyramidWinStreaks[lvl] / constants.FrontierStagesPerChallenge) % constants.TotalPyramidRounds)
	}
	id := m.GetPyramidFloorTemplateID()
	itemIndex := int(localID) - int(pyramidFloorTemplates[id].NumTrainers) - 1
	if itemIndex < 0 {
		itemIndex = 0
	}
	seedIdx := (itemIndex & 1) * 2
	seed := (uint32(m.State.PyramidRandoms[seedIdx+1]) << 16) | uint32(m.State.PyramidRandoms[seedIdx])
	lcg := rng.LocalRandomSeed(seed)
	for i := 0; i < itemIndex/2; i++ {
		lcg.LocalRandom()
	}
	randVal := uint8(lcg.LocalRandom() % 100)
	slotIdx := pyramidPickupItemOffsets[floor]
	for ; slotIdx < len(pyramidPickupItemSlots); slotIdx++ {
		if randVal < pyramidPickupItemSlots[slotIdx][0] {
			break
		}
	}
	if slotIdx >= len(pyramidPickupItemSlots) {
		slotIdx = len(pyramidPickupItemSlots) - 1
	}
	return pyramidPickupItems[round][pyramidPickupItemSlots[slotIdx][1]]
}

// HidePyramidItem oculta un objeto recogido en el piso actual (PBH: HidePyramidItem).
func (m *FrontierManager) HidePyramidItem(localID uint8) {
	if m == nil || m.State == nil {
		return
	}
	for i := uint8(0); i < m.State.Pyramid.ObjectCount; i++ {
		if m.State.Pyramid.Objects[i].LocalID == localID {
			m.State.Pyramid.Objects[i].IsHidden = true
			if localID > 0 && localID <= 16 {
				m.State.Pyramid.PickedItemsMask |= 1 << (localID - 1)
			}
			break
		}
	}
}

// GetPyramidPostBattleHint calcula el tipo de pista y valor (dirección 0=Up/1=Left/2=Right/3=Down,
// objetos restantes o entrenadores restantes) tras vencer al entrenador localID
// (PBH: ShowPostBattleHintText + GetPostBattleDirectionHintTextIndex en src/battle_pyramid.c:1045-1280).
func (m *FrontierManager) GetPyramidPostBattleHint(localID uint8) (constants.PyramidHint, int) {
	if m == nil || m.State == nil || localID == 0 {
		return constants.HintExitDirection, 0
	}
	idx := int(localID - 1)
	if idx >= len(pyramidHintTextTypes) {
		idx = 0
	}
	hintType := pyramidHintTextTypes[idx]

	var trainerX, trainerY int16
	for i := uint8(0); i < m.State.Pyramid.ObjectCount; i++ {
		if m.State.Pyramid.Objects[i].LocalID == localID {
			trainerX = m.State.Pyramid.Objects[i].X
			trainerY = m.State.Pyramid.Objects[i].Y
			break
		}
	}

	resolveDir := func(minDist int16, fallback constants.PyramidHint) (constants.PyramidHint, int) {
		dx := m.State.Pyramid.ExitX - trainerX
		dy := m.State.Pyramid.ExitY - trainerY
		if dx >= minDist || dx <= -minDist || dy >= minDist || dy <= -minDist || fallback == constants.HintExitDirection {
			var dir int
			switch {
			case dx > 0 && dy > 0:
				if dx >= dy {
					dir = 2
				} else {
					dir = 3
				}
			case dx < 0 && dy < 0:
				if dx > dy {
					dir = 0
				} else {
					dir = 1
				}
			case dx == 0:
				if dy > 0 {
					dir = 3
				} else {
					dir = 0
				}
			case dy == 0:
				if dx > 0 {
					dir = 2
				} else {
					dir = 1
				}
			case dx < 0:
				if dx+dy > 0 {
					dir = 3
				} else {
					dir = 1
				}
			default:
				if ^(dx + dy) >= 0 {
					dir = 0
				} else {
					dir = 2
				}
			}
			return constants.HintExitDirection, dir
		}
		return fallback, 0
	}

	switch hintType {
	case constants.HintExitShortRemainingTrainers:
		hintType, _ = resolveDir(8, constants.HintRemainingTrainers)
	case constants.HintExitShortRemainingItems:
		hintType, _ = resolveDir(8, constants.HintRemainingItems)
	case constants.HintExitMediumRemainingTrainers:
		hintType, _ = resolveDir(16, constants.HintRemainingTrainers)
	case constants.HintExitMediumRemainingItems:
		hintType, _ = resolveDir(16, constants.HintRemainingItems)
	case constants.HintExitFarRemainingTrainers:
		hintType, _ = resolveDir(24, constants.HintRemainingTrainers)
	case constants.HintExitFarRemainingItems:
		hintType, _ = resolveDir(24, constants.HintRemainingItems)
	}

	switch hintType {
	case constants.HintExitDirection:
		return resolveDir(8, constants.HintExitDirection)
	case constants.HintRemainingItems:
		rem := 0
		for i := uint8(0); i < m.State.Pyramid.ObjectCount; i++ {
			obj := m.State.Pyramid.Objects[i]
			if !obj.IsTrainer && !obj.IsHidden {
				rem++
			}
		}
		return constants.HintRemainingItems, rem
	case constants.HintRemainingTrainers:
		id := m.GetPyramidFloorTemplateID()
		rem := int(pyramidFloorTemplates[id].NumTrainers)
		for i := 0; i < constants.MaxPyramidTrainers; i++ {
			if (m.State.PyramidTrainerFlags & (1 << i)) != 0 {
				rem--
			}
		}
		if rem < 0 {
			rem = 0
		}
		return constants.HintRemainingTrainers, rem
	}
	return constants.HintExitDirection, 0
}

// UpdatePyramidWinStreak incrementa la racha y récord de la Pirámide (PBH: UpdatePyramidWinStreak).
func (m *FrontierManager) UpdatePyramidWinStreak() {
	if m == nil || m.State == nil || m.State.LvlMode >= constants.FrontierLvlModeCount {
		return
	}
	lvl := m.State.LvlMode
	if m.State.PyramidWinStreaks[lvl] < 999 {
		m.State.PyramidWinStreaks[lvl]++
	}
	if m.State.PyramidWinStreaks[lvl] > m.State.PyramidRecordStreaks[lvl] {
		m.State.PyramidRecordStreaks[lvl] = m.State.PyramidWinStreaks[lvl]
	}
}

// UpdatePyramidLightRadius ajusta o incrementa el radio de visibilidad (máximo 120)
// (PBH: UpdatePyramidLightRadius en src/battle_pyramid.c:1126-1168).
func (m *FrontierManager) UpdatePyramidLightRadius(action constants.PyramidLightAction, amount uint8) {
	if m == nil || m.State == nil {
		return
	}
	switch action {
	case constants.PyramidLightSetRadius:
		m.State.PyramidLightRadius = amount
	case constants.PyramidLightIncrRadius:
		next := int(m.State.PyramidLightRadius) + int(amount)
		if next > 120 {
			next = 120
		}
		m.State.PyramidLightRadius = uint8(next)
	}
}

// ClearPyramidPartyHeldItems elimina los objetos equipados de los Pokémon seleccionados
// (PBH: ClearPyramidPartyHeldItems en src/battle_pyramid.c:1170-1182).
func (m *FrontierManager) ClearPyramidPartyHeldItems() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	for i := 0; i < constants.PartySize && i < len(m.Session.Party.Mons); i++ {
		for j := 0; j < constants.MaxFrontierPartySize; j++ {
			if m.State.SelectedPartyMons[j] != 0 && int(m.State.SelectedPartyMons[j]-1) == i {
				m.Session.Party.Mons[i].Box.HeldItem = constants.ItemNone
			}
		}
	}
}

// RestorePyramidPlayerParty restaura los movimientos Esquema y guarda el orden del equipo de la Pirámide
// (PBH: RestorePyramidPlayerParty en src/battle_pyramid.c:1203-1231).
func (m *FrontierManager) RestorePyramidPlayerParty() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	snap := m.snapshot()
	for i := 0; i < constants.FrontierPartySize; i++ {
		sel := m.State.SelectedPartyMons[i]
		if sel == 0 || int(sel-1) >= len(m.State.SavedPartyBackup.Mons) {
			continue
		}
		partyIdx := int(sel - 1)
		savedMon := &m.State.SavedPartyBackup.Mons[partyIdx]
		for j := 0; j < constants.FrontierPartySize && j < len(m.Session.Party.Mons); j++ {
			curMon := &m.Session.Party.Mons[j]
			if savedMon.Box.Species == curMon.Box.Species {
				for k := 0; k < constants.MaxMonMoves; k++ {
					found := false
					for l := 0; l < constants.MaxMonMoves; l++ {
						if savedMon.Box.Moves[l] == curMon.Box.Moves[k] {
							found = true
							break
						}
					}
					if !found {
						entity.SetMonMoveSlot(curMon, snap, constants.MoveSketch, uint8(k))
					}
				}
				m.State.SavedPartyBackup.Mons[partyIdx] = *curMon
				m.State.SelectedOrderFromParty[j] = uint8(partyIdx + 1)
				break
			}
		}
	}
	for i := 0; i < constants.FrontierPartySize; i++ {
		m.State.SelectedPartyMons[i] = uint16(m.State.SelectedOrderFromParty[i])
	}
}

// LocalIdToPyramidTrainerID traduce el localId (1-indexed) del NPC al trainerId del piso.
func (m *FrontierManager) LocalIdToPyramidTrainerID(localID uint8) uint16 {
	if m == nil || m.State == nil || localID == 0 || int(localID-1) >= len(m.State.TrainerIDs) {
		return 0xFFFF
	}
	return m.State.TrainerIDs[localID-1]
}

// GetBattlePyramidTrainerFlag devuelve si el entrenador localID ya fue vencido.
func (m *FrontierManager) GetBattlePyramidTrainerFlag(localID uint8) bool {
	if m == nil || m.State == nil || localID == 0 || localID > constants.MaxPyramidTrainers {
		return false
	}
	return (m.State.PyramidTrainerFlags & (1 << (localID - 1))) != 0
}

// MarkApproachingPyramidTrainersAsBattled marca los entrenadores enfrentados en el piso actual.
func (m *FrontierManager) MarkApproachingPyramidTrainersAsBattled() {
	if m == nil || m.State == nil {
		return
	}
	m.markPyramidTrainerBattled(m.State.OpponentA)
	if (m.State.BattleTypeFlags & constants.BattleTypeTwoOpponents) != 0 {
		m.markPyramidTrainerBattled(m.State.OpponentB)
	}
}

func (m *FrontierManager) markPyramidTrainerBattled(trainerID uint16) {
	for i := 0; i < constants.MaxPyramidTrainers; i++ {
		if m.State.TrainerIDs[i] == trainerID {
			m.State.PyramidTrainerFlags |= 1 << i
		}
	}
}

// GenerateBattlePyramidWildMon genera el Pokémon salvaje del encuentro en la Pirámide
// a partir de CatalogSnapshot.PyramidWildMons (PBH: GenerateBattlePyramidWildMon en src/battle_pyramid.c:1566-1637).
// Aplica UBFIX: verifica PyramidWinStreaks[m.State.LvlMode] >= 140 en lugar de indexar con monLevel.
func (m *FrontierManager) GenerateBattlePyramidWildMon(slotIndex uint8) bool {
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
	round := int((m.State.PyramidWinStreaks[lvlMode] / constants.FrontierStagesPerChallenge) % constants.TotalPyramidRounds)
	var table []model.PyramidWildMon
	if lvlMode != constants.FrontierLvl50 {
		if round < len(snap.PyramidWildMons.OpenLevelRounds) {
			table = snap.PyramidWildMons.OpenLevelRounds[round]
		}
	} else {
		if round < len(snap.PyramidWildMons.Level50Rounds) {
			table = snap.PyramidWildMons.Level50Rounds[round]
		}
	}
	if len(table) == 0 {
		return false
	}
	idx := int(slotIndex)
	if idx >= len(table) {
		idx = 0
	}
	wm := table[idx]
	enemy := &m.EnemyParty.Mons[0]

	var monLevel int
	if lvlMode != constants.FrontierLvl50 {
		monLevel = int(m.SetFacilityPtrsGetLevel()) - int(wm.Level) - 5 + int(m.rng().Random()%11)
	} else {
		monLevel = int(wm.Level) - 5 + int(m.rng().Random()%11)
	}
	if monLevel < 1 {
		monLevel = 1
	}
	if monLevel > constants.MaxLevel {
		monLevel = constants.MaxLevel
	}

	ctx := entity.CreateContext{BattleCfg: m.battleCfg()}
	entity.CreateMon(m.rng(), snap, ctx, enemy, wm.Species, uint8(monLevel), m.rng().Random32(), entity.OTIDPlayerID())

	sp := speciesInfo(snap, wm.Species)
	switch wm.AbilityNum {
	case 0, 1:
		enemy.Box.AbilityNum = wm.AbilityNum
	default:
		if sp.Abilities[1] != constants.AbilityNone {
			enemy.Box.AbilityNum = uint8(enemy.Box.Personality % 2)
		} else {
			enemy.Box.AbilityNum = 0
		}
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		entity.SetMonMoveSlot(enemy, snap, wm.Moves[i], uint8(i))
	}

	// UBFIX PBH (src/battle_pyramid.c:1624): indexar con lvlMode, no con monLevel.
	if m.State.PyramidWinStreaks[lvlMode] >= 140 {
		iv := uint8((m.rng().Random() % 17) + 15)
		for s := constants.Stat(0); s < constants.NumStats; s++ {
			enemy.Box.IVs[s] = iv
		}
	}
	entity.CalculateMonStats(enemy, snap, ctx.BattleCfg)
	return true
}

// GetPyramidRunMultiplier devuelve el multiplicador de huida del piso actual (80..128)
// (PBH: GetPyramidRunMultiplier en src/battle_pyramid.c:1640-1644).
func (m *FrontierManager) GetPyramidRunMultiplier() uint8 {
	return pyramidFloorTemplates[m.GetPyramidFloorTemplateID()].RunMultiplier
}

// CurrentBattlePyramidLocation devuelve FLOOR, TOP o NONE según el mapa actual
// (PBH: CurrentBattlePyramidLocation en src/battle_pyramid.c:1646-1654).
func (m *FrontierManager) CurrentBattlePyramidLocation() constants.PyramidLocation {
	switch m.currentMapLayoutID() {
	case constants.LayoutBattleFrontierBattlePyramidFloor:
		return constants.PyramidLocationFloor
	case constants.LayoutBattleFrontierBattlePyramidTop:
		return constants.PyramidLocationTop
	default:
		return constants.PyramidLocationNone
	}
}

// InBattlePyramid devuelve true si el jugador está dentro de un piso o la cima de la Pirámide
// (PBH: InBattlePyramid_ en src/battle_pyramid.c:1656-1660).
func (m *FrontierManager) InBattlePyramid() bool {
	return m.CurrentBattlePyramidLocation() != constants.PyramidLocationNone
}

// PausePyramidChallenge pausa el desafío restaurando el equipo guardado
// (PBH: PausePyramidChallenge en src/battle_pyramid.c:1662-1671).
func (m *FrontierManager) PausePyramidChallenge() {
	if m.CurrentBattlePyramidLocation() != constants.PyramidLocationNone {
		m.RestorePyramidPlayerParty()
		m.State.ChallengeStatus = constants.ChallengeStatusPaused
		if ws := m.ws(); ws != nil {
			ws.VarSet(constants.VarTempPlayingPyramidMusic, 0)
		}
		if m.Session != nil && m.Session.Party != nil {
			*m.Session.Party = m.State.SavedPartyBackup
		}
	}
}

// GetBattlePyramidPickupItemID devuelve un objeto aleatorio para la habilidad Recogida dentro de la Pirámide
// (PBH: GetBattlePyramidPickupItemId en src/battle_pyramid.c:2182-2203).
func (m *FrontierManager) GetBattlePyramidPickupItemID() constants.Item {
	if m == nil || m.State == nil {
		return constants.ItemHyperPotion
	}
	lvl := m.State.LvlMode
	round := 0
	if lvl < constants.FrontierLvlModeCount {
		round = int(m.State.PyramidWinStreaks[lvl] / constants.FrontierStagesPerChallenge)
	}
	if round >= constants.TotalPyramidRounds {
		round = constants.TotalPyramidRounds - 1
	}
	r := int(m.rng().Random() % 100)
	slot := constants.PickupItemsPerRound - 1
	for i, pct := range pyramidPickupPercentages {
		if pct > r {
			slot = i
			break
		}
	}
	return pyramidPickupItems[round][slot]
}
