// PBH Ref: include/trainer_hill.h, src/trainer_hill.c
// Colina Desafío (Trainer Hill): 4 modos (Normal, Variety, Unique, Expert), 4 pisos de
// 16x16 metatiles dinámicos, 8 entrenadores por reto (2 por piso), cronómetro (máx. 215999
// frames = 59:59.98), premios escalados por tiempo y modo, banderas de derrota y creación de equipos.
// Nota de portado: se descarta la ventana gráfica PrintOnTrainerHillRecordsWindow y la paleta
// e-Reader de GBA; se provee TrainerHillRecordsView puro.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const (
	// HillMaxTime es el tiempo máximo en frames de 60Hz (60*60*60 - 1 = 215999; PBH: HILL_MAX_TIME).
	HillMaxTime uint32 = 215999
)

// Listas exactas de premios por tiempo de Colina Desafío (PBH: sPrizeListSets en src/trainer_hill.c:150-207).
var trainerHillPrizeListSets = [2][constants.NumTrainerHillPrizeLists][6]constants.Item{
	{
		{constants.ItemRareCandy, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemLuxuryBall, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemMaxRevive, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemMaxEther, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemElixir, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMRoar, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMSludgeBomb, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMToxic, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMSunnyDay, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMEarthquake, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
	},
	{
		{constants.ItemRareCandy, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemLuxuryBall, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemMaxRevive, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemMaxEther, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemElixir, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMBrickBreak, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMTorment, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMSkillSwap, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMGigaDrain, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
		{constants.ItemTMAttract, constants.ItemEther, constants.ItemMaxPotion, constants.ItemRevive, constants.ItemFluffyTail, constants.ItemGreatBall},
	},
}

var trainerHillPartySlots = [constants.HillTrainersPerFloor][constants.PartySize / 2]int{
	{0, 1, 2},
	{3, 4, 5},
}

// TrainerHillTimeRecord representa un récord formateado para UI cliente.
type TrainerHillTimeRecord struct {
	Mode            constants.TrainerHillMode
	Frames          uint32
	Minutes         uint32
	SecondsWhole    uint32
	SecondsFraction uint32
}

// CallTrainerHillFunction despacha todas las subfunciones TRAINER_HILL_FUNC_*
// (PBH: CallTrainerHillFunction en src/trainer_hill.c:280-285).
func (m *FrontierManager) CallTrainerHillFunction(fn constants.TrainerHillFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
	}
	th := &m.State.TrainerHill

	switch fn {
	case constants.TrainerHillFuncStart:
		m.TrainerHillStartChallenge()
	case constants.TrainerHillFuncGetOwnerState:
		res := uint16(0)
		if th.SpokeToOwner {
			res++
		}
		if th.ReceivedPrize && th.CheckedFinalTime {
			res++
		}
		th.SpokeToOwner = true
		m.State.TrainerHillState.Active = false
		if ws != nil {
			ws.SpecialVarResult = res
		}
	case constants.TrainerHillFuncGivePrize:
		res := m.GiveTrainerHillPrize()
		if ws != nil {
			ws.SpecialVarResult = res
		}
	case constants.TrainerHillFuncCheckFinalTime:
		res := m.CheckTrainerHillFinalTime()
		if ws != nil {
			ws.SpecialVarResult = res
		}
	case constants.TrainerHillFuncResumeTimer:
		if !th.SpokeToOwner {
			if th.Timer >= HillMaxTime {
				th.Timer = HillMaxTime
			} else {
				m.State.TrainerHillState.Active = true
			}
		}
	case constants.TrainerHillFuncSetLost:
		th.HasLost = true
	case constants.TrainerHillFuncGetChallengeStatus:
		if ws != nil {
			switch {
			case th.HasLost:
				th.HasLost = false
				ws.SpecialVarResult = uint16(constants.TrainerHillPlayerStatusLost)
			case th.MaybeECardScanDuringChallenge:
				th.MaybeECardScanDuringChallenge = false
				ws.SpecialVarResult = uint16(constants.TrainerHillPlayerStatusECardScanned)
			default:
				ws.SpecialVarResult = uint16(constants.TrainerHillPlayerStatusNormal)
			}
		}
	case constants.TrainerHillFuncGetChallengeTime:
		rec := FormatTrainerHillTime(th.Mode, th.Timer)
		m.State.LastBufferedName1 = fmt.Sprintf("%2d", rec.Minutes)
		m.State.LastBufferedName2 = fmt.Sprintf("%2d.%02d", rec.SecondsWhole, rec.SecondsFraction)
	case constants.TrainerHillFuncGetAllFloorsUsed:
		if ws != nil {
			numFloors := m.GetNumFloorsInTrainerHillChallenge()
			ws.SpecialVarResult = boolToU16(numFloors == constants.NumTrainerHillFloors)
		}
	case constants.TrainerHillFuncGetInEReaderMode:
		if ws != nil {
			ws.SpecialVarResult = 0
		}
	case constants.TrainerHillFuncInChallenge:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(m.InTrainerHillChallenge())
		}
	case constants.TrainerHillFuncPostBattleText:
		m.State.LastBufferedText = "trainer_hill_after"
	case constants.TrainerHillFuncSetAllTrainerFlags:
		m.State.TrainerFlags = 0xFF
		m.State.TrainerHillState.DefeatedFlags = 0xFF
	case constants.TrainerHillFuncGetGameSaved:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(m.State.SavedGame)
		}
	case constants.TrainerHillFuncSetGameSaved:
		m.State.SavedGame = true
	case constants.TrainerHillFuncClearGameSaved:
		m.State.SavedGame = false
	case constants.TrainerHillFuncGetWon:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(!th.HasLost)
		}
	case constants.TrainerHillFuncSetMode:
		mode := constants.TrainerHillMode(arg5)
		if mode < constants.NumTrainerHillModes {
			th.Mode = mode
			th.BestTime = m.State.TrainerHillTimes[mode]
			m.loadTrainerHillModeData(mode)
		}
	}
}

// ResetTrainerHillResults inicializa los tiempos récord de los 4 modos a HILL_MAX_TIME
// (PBH: ResetTrainerHillResults en src/trainer_hill.c:287-299).
func (m *FrontierManager) ResetTrainerHillResults() {
	if m == nil || m.State == nil {
		return
	}
	m.State.SavedGame = false
	m.State.TrainerHill.BestTime = 0
	for i := 0; i < int(constants.NumTrainerHillModes); i++ {
		m.State.TrainerHillTimes[i] = HillMaxTime
	}
}

// TrainerHillStartChallenge inicia el cronómetro y limpia banderas del reto
// (PBH: TrainerHillStartChallenge en src/trainer_hill.c:395-415).
func (m *FrontierManager) TrainerHillStartChallenge() {
	if m == nil || m.State == nil {
		return
	}
	th := &m.State.TrainerHill
	th.Field3D6E0F = true
	th.Unk3D6C = 0
	th.Timer = 0
	th.SpokeToOwner = false
	th.CheckedFinalTime = false
	th.MaybeECardScanDuringChallenge = false
	th.ReceivedPrize = false
	th.HasLost = false
	m.State.TrainerFlags = 0
	m.State.BattleOutcome = 0
	m.State.TrainerHillState.Active = true
	m.State.TrainerHillState.DefeatedFlags = 0
	m.loadTrainerHillModeData(th.Mode)
}

// TickTrainerHillTimer avanza el cronómetro de Colina Desafío (tope HILL_MAX_TIME).
func (m *FrontierManager) TickTrainerHillTimer(frames uint32) {
	if m == nil || m.State == nil || !m.State.TrainerHillState.Active {
		return
	}
	if m.State.TrainerHill.Timer+frames >= HillMaxTime {
		m.State.TrainerHill.Timer = HillMaxTime
	} else {
		m.State.TrainerHill.Timer += frames
	}
}

// CheckTrainerHillFinalTime compara el tiempo obtenido contra bestTime y actualiza el récord
// (PBH: CheckFinalTime en src/trainer_hill.c:453-471).
func (m *FrontierManager) CheckTrainerHillFinalTime() uint16 {
	if m == nil || m.State == nil {
		return 2
	}
	th := &m.State.TrainerHill
	var res uint16
	if th.CheckedFinalTime {
		res = 2
	} else if th.BestTime > th.Timer {
		th.BestTime = th.Timer
		if th.Mode < constants.NumTrainerHillModes {
			m.State.TrainerHillTimes[th.Mode] = th.Timer
		}
		res = 0
	} else {
		res = 1
	}
	th.CheckedFinalTime = true
	return res
}

// GiveTrainerHillPrize calcula y entrega el premio de Colina Desafío (0=ok, 1=mochila llena, 2=ya recibido)
// (PBH: GiveChallengePrize en src/trainer_hill.c:431-449).
func (m *FrontierManager) GiveTrainerHillPrize() uint16 {
	if m == nil || m.State == nil {
		return 2
	}
	th := &m.State.TrainerHill
	if m.GetNumFloorsInTrainerHillChallenge() != constants.NumTrainerHillFloors || th.ReceivedPrize {
		return 2
	}
	item := m.GetTrainerHillPrizeItemID()
	if m.Session != nil && m.Session.Bag != nil && m.Session.Bag.AddItem(item, 1, m.bagCtx()) {
		th.ReceivedPrize = true
		return 0
	}
	return 1
}

// GetTrainerHillPrizeItemID calcula el premio exacto según modo, trainerNums, GAME_CLEAR y minutos
// (PBH: GetPrizeListId + GetPrizeItemId en src/trainer_hill.c:1032-1115).
func (m *FrontierManager) GetTrainerHillPrizeItemID() constants.Item {
	modeData := m.activeTrainerHillModeData()
	if modeData == nil || len(modeData.Floors) == 0 {
		return constants.ItemGreatBall
	}

	trainerNumSum := 0
	var prizeListID uint8
	for i := 0; i < len(modeData.Floors) && i < constants.NumTrainerHillFloors; i++ {
		f := &modeData.Floors[i]
		trainerNumSum += int(f.TrainerNum1) + int(f.TrainerNum2)
		prizeListID ^= f.TrainerNum1 & 0x1F
		prizeListID ^= f.TrainerNum2 & 0x1F
	}
	setIdx := (trainerNumSum / 256) % len(trainerHillPrizeListSets)

	allowTMs := m.flagGet(constants.FlagSysGameClear) && modeData.NumTrainers == constants.NumTrainerHillTrainers
	if allowTMs {
		prizeListID %= constants.NumTrainerHillPrizeLists
	} else {
		prizeListID %= constants.NumTrainerHillPrizeLists / 2
	}
	if m.State.TrainerHill.Mode == constants.HillModeExpert {
		prizeListID = (prizeListID + 1) % constants.NumTrainerHillPrizeLists
	}

	minutes := int(m.State.TrainerHill.Timer) / (60 * 60)
	var slot int
	switch {
	case minutes < 12:
		slot = 0
	case minutes < 13:
		slot = 1
	case minutes < 14:
		slot = 2
	case minutes < 16:
		slot = 3
	case minutes < 18:
		slot = 4
	default:
		slot = 5
	}
	return trainerHillPrizeListSets[setIdx][prizeListID][slot]
}

// FormatTrainerHillTime convierte frames (60Hz) al formato MM:SS.CC de Colina Desafío
// (PBH: BufferChallengeTime en src/trainer_hill.c:509-526).
func FormatTrainerHillTime(mode constants.TrainerHillMode, frames uint32) TrainerHillTimeRecord {
	total := frames
	if total >= HillMaxTime {
		total = HillMaxTime
	}
	minutes := total / (60 * 60)
	total %= 60 * 60
	secWhole := total / 60
	total %= 60
	secFrac := (total * 168) / 100
	return TrainerHillTimeRecord{
		Mode:            mode,
		Frames:          frames,
		Minutes:         minutes,
		SecondsWhole:    secWhole,
		SecondsFraction: secFrac,
	}
}

// GetTrainerHillRecordsView devuelve la tabla de récords de los 4 modos para el cliente.
func (m *FrontierManager) GetTrainerHillRecordsView() [constants.NumTrainerHillModes]TrainerHillTimeRecord {
	var out [constants.NumTrainerHillModes]TrainerHillTimeRecord
	for mode := constants.TrainerHillMode(0); mode < constants.NumTrainerHillModes; mode++ {
		frames := HillMaxTime
		if m != nil && m.State != nil {
			frames = m.State.TrainerHillTimes[mode]
		}
		out[mode] = FormatTrainerHillTime(mode, frames)
	}
	return out
}

// InTrainerHill devuelve true si el jugador está en los pisos 1F-4F de Colina Desafío
// (PBH: InTrainerHill en src/trainer_hill.c:770-783).
func (m *FrontierManager) InTrainerHill() bool {
	layout := m.currentMapLayoutID()
	return layout == constants.LayoutTrainerHill1F ||
		layout == constants.LayoutTrainerHill2F ||
		layout == constants.LayoutTrainerHill3F ||
		layout == constants.LayoutTrainerHill4F
}

// GetCurrentTrainerHillMapID devuelve TRAINER_HILL_1F..ENTRANCE o 0
// (PBH: GetCurrentTrainerHillMapId en src/trainer_hill.c:785-803).
func (m *FrontierManager) GetCurrentTrainerHillMapID() constants.TrainerHillFloor {
	switch m.currentMapLayoutID() {
	case constants.LayoutTrainerHill1F:
		return constants.TrainerHill1F
	case constants.LayoutTrainerHill2F:
		return constants.TrainerHill2F
	case constants.LayoutTrainerHill3F:
		return constants.TrainerHill3F
	case constants.LayoutTrainerHill4F:
		return constants.TrainerHill4F
	case constants.LayoutTrainerHillRoof:
		return constants.TrainerHillRoof
	case constants.LayoutTrainerHillEntrance:
		return constants.TrainerHillEntrance
	default:
		return 0
	}
}

// InTrainerHillChallenge indica si hay un desafío de Colina Desafío activo
// (PBH: InTrainerHillChallenge en src/trainer_hill.c:553-566).
func (m *FrontierManager) InTrainerHillChallenge() bool {
	if m == nil || m.State == nil {
		return false
	}
	if ws := m.ws(); ws != nil && ws.VarGet(constants.VarTrainerHillIsActive) == 0 {
		return false
	}
	if m.State.TrainerHill.SpokeToOwner {
		return false
	}
	return m.GetCurrentTrainerHillMapID() != 0
}

// LocalIdToHillTrainerID traduce el localId del entrenador del piso (1..2).
func (m *FrontierManager) LocalIdToHillTrainerID(localID uint8) uint16 {
	if m == nil || m.State == nil || localID == 0 || int(localID-1) >= len(m.State.TrainerIDs) {
		return 0xFFFF
	}
	return m.State.TrainerIDs[localID-1]
}

// GetHillTrainerFlag consulta si el entrenador localID del piso actual ya fue derrotado
// (PBH: GetHillTrainerFlag en src/trainer_hill.c:833-839).
func (m *FrontierManager) GetHillTrainerFlag(localID uint8) bool {
	if m == nil || m.State == nil || localID == 0 {
		return false
	}
	floorIdx := m.currentTrainerHillFloorIndex()
	bitID := (floorIdx * constants.HillTrainersPerFloor) + int(localID-1)
	if bitID < 0 || bitID >= 8 {
		return false
	}
	return (m.State.TrainerFlags & (1 << bitID)) != 0
}

// SetHillTrainerFlag marca como derrotados a OpponentA (y OpponentB en combates dobles)
// (PBH: SetHillTrainerFlag en src/trainer_hill.c:841-866).
func (m *FrontierManager) SetHillTrainerFlag() {
	if m == nil || m.State == nil {
		return
	}
	floorIdx := m.currentTrainerHillFloorIndex()
	start := floorIdx * constants.HillTrainersPerFloor
	for i := 0; i < constants.HillTrainersPerFloor; i++ {
		if m.State.TrainerIDs[i] == m.State.OpponentA {
			m.State.TrainerFlags |= 1 << (start + i)
			break
		}
	}
	if (m.State.BattleTypeFlags & constants.BattleTypeTwoOpponents) != 0 {
		for i := 0; i < constants.HillTrainersPerFloor; i++ {
			if m.State.TrainerIDs[i] == m.State.OpponentB {
				m.State.TrainerFlags |= 1 << (start + i)
				break
			}
		}
	}
	m.State.TrainerHillState.DefeatedFlags = m.State.TrainerFlags
}

// GetTrainerHillSightRange devuelve el rango de visión del entrenador localID (1..2) del piso actual.
func (m *FrontierManager) GetTrainerHillSightRange(localID uint8) (uint8, bool) {
	if !m.InTrainerHill() || localID == 0 || localID > constants.HillTrainersPerFloor {
		return 0, false
	}
	floor := m.currentTrainerHillFloorData()
	if floor == nil {
		return 0, false
	}
	bits := (localID - 1) << 2
	return (floor.Map.TrainerRanges >> bits) & 0xF, true
}

// FillHillTrainerParty llena el equipo enemigo para un entrenador de Colina Desafío
// (PBH: FillHillTrainerParty en src/trainer_hill.c:903-907).
func (m *FrontierManager) FillHillTrainerParty() {
	m.zeroEnemyParty()
	m.createNPCTrainerHillParty(m.State.OpponentA, 0)
}

// FillHillTrainersParties llena ambos equipos enemigos en combate doble de Colina Desafío
// (PBH: FillHillTrainersParties en src/trainer_hill.c:909-914).
func (m *FrontierManager) FillHillTrainersParties() {
	m.zeroEnemyParty()
	m.createNPCTrainerHillParty(m.State.OpponentA, 0)
	m.createNPCTrainerHillParty(m.State.OpponentB, constants.PartySize/2)
}

func (m *FrontierManager) createNPCTrainerHillParty(trainerID uint16, firstMonID int) {
	if trainerID == 0 || trainerID > constants.HillTrainersPerFloor || m.EnemyParty == nil {
		return
	}
	floor := m.currentTrainerHillFloorData()
	if floor == nil {
		return
	}
	trIdx := int(trainerID - 1)
	tr := &floor.Trainers[trIdx]
	level := m.GetHighestLevelInPlayerParty()
	if level == 0 {
		level = constants.FrontierMaxLevel50
	}
	snap := m.snapshot()
	cfg := m.battleCfg()

	for partySlot := 0; partySlot < constants.PartySize/2; partySlot++ {
		dstIdx := firstMonID + partySlot
		if dstIdx >= len(m.EnemyParty.Mons) {
			break
		}
		srcIdx := trainerHillPartySlots[trIdx][partySlot]
		if srcIdx >= len(tr.Mons) {
			continue
		}
		src := &tr.Mons[srcIdx]
		btMon := BattleTowerPokemon{
			Species:     src.Species,
			HeldItem:    src.HeldItem,
			Moves:       src.Moves,
			Level:       src.Level,
			PPBonuses:   src.PPBonuses,
			EVs:         src.EVs,
			OTID:        src.OTID,
			IVs:         src.IVs,
			AbilityNum:  src.AbilityNum,
			Personality: src.Personality,
			Nickname:    src.Nickname,
			Friendship:  src.Friendship,
		}
		mon := &m.EnemyParty.Mons[dstIdx]
		m.CreateBattleTowerMon(mon, &btMon)
		if snap != nil {
			sp := speciesInfo(snap, mon.Box.Species)
			mon.Box.Experience = expForLevel(snap, sp.GrowthRate, level)
			mon.Level = level
			entity.CalculateMonStats(mon, snap, cfg)
		}
	}
}

// GetNumFloorsInTrainerHillChallenge devuelve el número de pisos del modo activo (4 en Emerald).
func (m *FrontierManager) GetNumFloorsInTrainerHillChallenge() uint8 {
	if md := m.activeTrainerHillModeData(); md != nil && md.NumFloors > 0 {
		return md.NumFloors
	}
	return constants.NumTrainerHillFloors
}

func (m *FrontierManager) loadTrainerHillModeData(mode constants.TrainerHillMode) {
	snap := m.snapshot()
	if snap == nil || int(mode) >= len(snap.TrainerHill) {
		return
	}
	cp := snap.TrainerHill[mode]
	if cp.NumFloors > 0 {
		m.State.TrainerHillState.ActiveModeData = &cp
	}
}

func (m *FrontierManager) activeTrainerHillModeData() *model.TrainerHillModeData {
	if m == nil || m.State == nil {
		return nil
	}
	if m.State.TrainerHillState.ActiveModeData != nil && m.State.TrainerHillState.ActiveModeData.Mode == m.State.TrainerHill.Mode {
		return m.State.TrainerHillState.ActiveModeData
	}
	m.loadTrainerHillModeData(m.State.TrainerHill.Mode)
	return m.State.TrainerHillState.ActiveModeData
}

func (m *FrontierManager) currentTrainerHillFloorIndex() int {
	switch m.currentMapLayoutID() {
	case constants.LayoutTrainerHill2F:
		return 1
	case constants.LayoutTrainerHill3F:
		return 2
	case constants.LayoutTrainerHill4F:
		return 3
	default:
		return 0
	}
}

func (m *FrontierManager) currentTrainerHillFloorData() *model.TrainerHillFloor {
	md := m.activeTrainerHillModeData()
	if md == nil || len(md.Floors) == 0 {
		return nil
	}
	idx := m.currentTrainerHillFloorIndex()
	if idx >= len(md.Floors) {
		idx = 0
	}
	return &md.Floors[idx]
}
