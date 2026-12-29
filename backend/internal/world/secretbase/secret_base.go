// PBH Ref: src/secret_base.c, include/secret_base.h
package secretbase

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes del subsistema de Bases Secretas (PBH: include/global.h + src/secret_base.c).
const (
	SecretBasesCount         = 20
	MaxRegisteredSecretBases = 10
	TrainerIDLength          = 4

	RegistryUnregistered uint8 = 0
	RegistryRegistered   uint8 = 1
	RegistryNew          uint8 = 2
)

// SecretBaseParty almacena la instantánea de hasta 6 Pokémon del dueño de la Base Secreta
// (PBH: struct SecretBaseParty en include/global.h).
type SecretBaseParty struct {
	Personality [constants.PartySize]uint32
	Moves       [constants.PartySize * constants.MaxMonMoves]constants.Move
	Species     [constants.PartySize]constants.SpeciesID
	HeldItems   [constants.PartySize]constants.Item
	Levels      [constants.PartySize]uint8
	EVs         [constants.PartySize]uint8
}

// SecretBase almacena los datos completos de una Base Secreta (PBH: struct SecretBase).
type SecretBase struct {
	SecretBaseID           constants.SecretBaseID
	ToRegister             bool
	Gender                 constants.TrainerGender
	BattledOwnerToday      bool
	RegistryStatus         uint8
	TrainerName            string
	TrainerID              [TrainerIDLength]uint8
	Language               constants.Language
	NumSecretBasesReceived uint16
	NumTimesEntered        uint8
	Decorations            [DecorMaxSecretBase]constants.DecorationID
	DecorationPositions    [DecorMaxSecretBase]uint8
	Party                  SecretBaseParty
}

// SecretBaseEntranceMetatiles empareja metatiles cerrado y abierto de entradas de Base Secreta.
type SecretBaseEntranceMetatiles struct {
	ClosedMetatileID constants.MetatileID
	OpenMetatileID   constants.MetatileID
}

var secretBaseEntranceMetatiles = [...]SecretBaseEntranceMetatiles{
	{constants.MetatileGeneralSecretBaseTreeLeft, constants.MetatileGeneralSecretBaseVineLeft},
	{constants.MetatileGeneralSecretBaseTreeRight, constants.MetatileGeneralSecretBaseVineRight},
	{constants.MetatileGeneralRedCaveIndent, constants.MetatileGeneralRedCaveOpen},
	{constants.MetatileGeneralYellowCaveIndent, constants.MetatileGeneralYellowCaveOpen},
	{constants.MetatileGeneralBlueCaveIndent, constants.MetatileGeneralBlueCaveOpen},
	{constants.MetatileFallarborBrownCaveIndent, constants.MetatileFallarborBrownCaveOpen},
	{constants.MetatileFortreeSecretBaseShrub, constants.MetatileFortreeSecretBaseShrubOpen},
}

// SecretBaseEntrancePosition describe mapa, warp y posición del PC al crear cada uno de los 24 grupos.
type SecretBaseEntrancePosition struct {
	MapNum    uint8
	WarpID    constants.WarpID
	ComputerX int16
	ComputerY int16
}

var secretBaseEntrancePositions = [constants.NumSecretBaseGroups]SecretBaseEntrancePosition{
	0:  {constants.MapNum(constants.MapSecretBaseRedCave1), 0, 1, 3},
	1:  {constants.MapNum(constants.MapSecretBaseRedCave2), 0, 5, 9},
	2:  {constants.MapNum(constants.MapSecretBaseRedCave3), 0, 1, 3},
	3:  {constants.MapNum(constants.MapSecretBaseRedCave4), 0, 7, 13},
	4:  {constants.MapNum(constants.MapSecretBaseBrownCave1), 0, 2, 3},
	5:  {constants.MapNum(constants.MapSecretBaseBrownCave2), 0, 9, 2},
	6:  {constants.MapNum(constants.MapSecretBaseBrownCave3), 0, 13, 4},
	7:  {constants.MapNum(constants.MapSecretBaseBrownCave4), 0, 1, 2},
	8:  {constants.MapNum(constants.MapSecretBaseBlueCave1), 0, 1, 3},
	9:  {constants.MapNum(constants.MapSecretBaseBlueCave2), 0, 1, 2},
	10: {constants.MapNum(constants.MapSecretBaseBlueCave3), 0, 3, 15},
	11: {constants.MapNum(constants.MapSecretBaseBlueCave4), 0, 3, 14},
	12: {constants.MapNum(constants.MapSecretBaseYellowCave1), 0, 9, 3},
	13: {constants.MapNum(constants.MapSecretBaseYellowCave2), 0, 8, 7},
	14: {constants.MapNum(constants.MapSecretBaseYellowCave3), 0, 3, 6},
	15: {constants.MapNum(constants.MapSecretBaseYellowCave4), 0, 5, 9},
	16: {constants.MapNum(constants.MapSecretBaseTree1), 0, 2, 3},
	17: {constants.MapNum(constants.MapSecretBaseTree2), 0, 5, 6},
	18: {constants.MapNum(constants.MapSecretBaseTree3), 0, 15, 3},
	19: {constants.MapNum(constants.MapSecretBaseTree4), 0, 4, 10},
	20: {constants.MapNum(constants.MapSecretBaseShrub1), 0, 3, 3},
	21: {constants.MapNum(constants.MapSecretBaseShrub2), 0, 1, 2},
	22: {constants.MapNum(constants.MapSecretBaseShrub3), 0, 7, 8},
	23: {constants.MapNum(constants.MapSecretBaseShrub4), 0, 9, 6},
}

var secretBaseOwnerGfxIDs = [10]constants.ObjEventGfx{
	// Male
	constants.ObjEventGfxYoungster,
	constants.ObjEventGfxBugCatcher,
	constants.ObjEventGfxRichBoy,
	constants.ObjEventGfxCamper,
	constants.ObjEventGfxMan3,
	// Female
	constants.ObjEventGfxLass,
	constants.ObjEventGfxGirl3,
	constants.ObjEventGfxWoman2,
	constants.ObjEventGfxPicnicker,
	constants.ObjEventGfxWoman5,
}

// SecretBaseRecordMixer agrupa las bases de un amigo durante Record Mixing (PBH: struct SecretBaseRecordMixer).
type SecretBaseRecordMixer struct {
	SecretBases [SecretBasesCount]SecretBase
	Version     constants.GameVersion
	Language    constants.Language
}

// SecretBaseManager encapsula las 20 bases secretas, habitación del jugador e inventario de decoraciones sin globales.
type SecretBaseManager struct {
	Bases                 [SecretBasesCount]SecretBase
	PlayerRoomDecorations [DecorMaxPlayersHouse]constants.DecorationID
	PlayerRoomPositions   [DecorMaxPlayersHouse]uint8
	Inventory             DecorationInventory

	CurSecretBaseID    constants.SecretBaseID
	InFriendSecretBase bool
	StepCallbackState  uint8
	LastStepX          int16
	LastStepY          int16
}

// NewSecretBaseManager crea un gestor inicializado en limpio.
func NewSecretBaseManager() *SecretBaseManager {
	return &SecretBaseManager{}
}

// ClearSecretBases reinicia las 20 ranuras de Bases Secretas (PBH: ClearSecretBases).
func (m *SecretBaseManager) ClearSecretBases() {
	m.Bases = [SecretBasesCount]SecretBase{}
}

// GetEntrancePositionForBaseID devuelve los datos de mapa/warp/PC para un SecretBaseID.
func GetEntrancePositionForBaseID(baseID constants.SecretBaseID) (SecretBaseEntrancePosition, bool) {
	groupIdx := uint8(baseID) / 10
	if groupIdx >= constants.NumSecretBaseGroups {
		return SecretBaseEntrancePosition{}, false
	}
	return secretBaseEntrancePositions[groupIdx], true
}

// TrySetCurSecretBaseIndex busca CurSecretBaseID en Bases[0..19] y actualiza VAR_CURRENT_SECRET_BASE
// (PBH: TrySetCurSecretBaseIndex).
func (m *SecretBaseManager) TrySetCurSecretBaseIndex(ws *state.WorldState) bool {
	for i := 0; i < SecretBasesCount; i++ {
		if m.CurSecretBaseID != 0 && m.Bases[i].SecretBaseID == m.CurSecretBaseID {
			if ws != nil {
				ws.VarSet(constants.VarCurrentSecretBase, uint16(i))
				ws.SpecialVarResult = 1
			}
			return true
		}
	}
	if ws != nil {
		ws.SpecialVarResult = 0
	}
	return false
}

// CheckPlayerHasSecretBase devuelve true si Bases[0] tiene una ubicación asignada (PBH: CheckPlayerHasSecretBase).
func (m *SecretBaseManager) CheckPlayerHasSecretBase() bool {
	return m.Bases[0].SecretBaseID != 0
}

// GetSecretBaseTypeInFrontOfPlayer detecta el estilo de entrada frente al jugador (PBH: GetSecretBaseTypeInFrontOfPlayer_).
func GetSecretBaseTypeInFrontOfPlayer(wm *movement.WorldMovement) constants.SecretBaseStyle {
	if wm == nil || wm.MapView == nil {
		return 0
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	switch mb {
	case constants.MBSecretBaseSpotRedCave, constants.MBSecretBaseSpotRedCaveOpen:
		return constants.SecretBaseRedCave
	case constants.MBSecretBaseSpotBrownCave, constants.MBSecretBaseSpotBrownCaveOpen:
		return constants.SecretBaseBrownCave
	case constants.MBSecretBaseSpotBlueCave, constants.MBSecretBaseSpotBlueCaveOpen:
		return constants.SecretBaseBlueCave
	case constants.MBSecretBaseSpotYellowCave, constants.MBSecretBaseSpotYellowCaveOpen:
		return constants.SecretBaseYellowCave
	case constants.MBSecretBaseSpotTreeLeft, constants.MBSecretBaseSpotTreeLeftOpen,
		constants.MBSecretBaseSpotTreeRight, constants.MBSecretBaseSpotTreeRightOpen:
		return constants.SecretBaseTree
	case constants.MBSecretBaseSpotShrub, constants.MBSecretBaseSpotShrubOpen:
		return constants.SecretBaseShrub
	default:
		return 0
	}
}

// ToggleSecretBaseEntranceMetatile alterna el metatile frente al jugador entre cerrado y abierto
// (PBH: ToggleSecretBaseEntranceMetatile).
func ToggleSecretBaseEntranceMetatile(wm *movement.WorldMovement) bool {
	if wm == nil || wm.MapView == nil {
		return false
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	tileID := constants.MetatileID(wm.MapView.GetMetatileIDAt(int(x), int(y)))
	for _, pair := range secretBaseEntranceMetatiles {
		if pair.ClosedMetatileID == tileID {
			wm.MapView.SetMetatileIDAt(int(x), int(y), uint16(pair.OpenMetatileID)|mapgrid.MapGridImpassable)
			return true
		}
	}
	for _, pair := range secretBaseEntranceMetatiles {
		if pair.OpenMetatileID == tileID {
			wm.MapView.SetMetatileIDAt(int(x), int(y), uint16(pair.ClosedMetatileID)|mapgrid.MapGridImpassable)
			return true
		}
	}
	return false
}

// SetPlayerSecretBase asigna CurSecretBaseID como la Base Secreta del jugador (Bases[0]) (PBH: SetPlayerSecretBase).
func (m *SecretBaseManager) SetPlayerSecretBase(
	ws *state.WorldState,
	profile state.PlayerProfilePort,
	language constants.Language,
) {
	b := &m.Bases[0]
	b.SecretBaseID = m.CurSecretBaseID
	b.Language = language
	if profile != nil {
		tid := profile.TrainerID()
		b.TrainerID = [TrainerIDLength]uint8{
			uint8(tid),
			uint8(tid >> 8),
			uint8(tid >> 16),
			uint8(tid >> 24),
		}
		b.TrainerName = profile.PlayerName()
		b.Gender = profile.PlayerGender()
		if ws != nil {
			ws.VarSet(constants.VarSecretBaseMap, uint16(profile.CurrentMapSec()))
		}
	}
	if ws != nil {
		ws.VarSet(constants.VarCurrentSecretBase, 0)
	}
}

// SetOccupiedSecretBaseEntranceMetatiles abre las entradas del mapa actual que correspondan a bases ocupadas
// (PBH: SetOccupiedSecretBaseEntranceMetatiles).
func (m *SecretBaseManager) SetOccupiedSecretBaseEntranceMetatiles(mv *mapgrid.MapView, resolveBaseID func(string) constants.SecretBaseID) {
	if mv == nil || resolveBaseID == nil {
		return
	}
	for _, bg := range mv.Header.BgEvents {
		if bg.Type != "secret_base" {
			continue
		}
		baseID := resolveBaseID(bg.SecretBaseID)
		if baseID == 0 {
			continue
		}
		for j := 0; j < SecretBasesCount; j++ {
			if m.Bases[j].SecretBaseID == baseID {
				x := int(bg.X + mapgrid.MapOffset)
				y := int(bg.Y + mapgrid.MapOffset)
				tileID := constants.MetatileID(mv.GetMetatileIDAt(x, y))
				for _, pair := range secretBaseEntranceMetatiles {
					if pair.ClosedMetatileID == tileID {
						mv.SetMetatileIDAt(x, y, uint16(pair.OpenMetatileID)|mapgrid.MapGridImpassable)
						break
					}
				}
				break
			}
		}
	}
}

// CurMapIsSecretBase indica si el mapa actual pertenece al grupo de Bases Secretas (PBH: CurMapIsSecretBase).
func CurMapIsSecretBase(wm *movement.WorldMovement) bool {
	if wm == nil {
		return false
	}
	return uint8(wm.Location.MapGroup) == constants.MapGroup(constants.MapSecretBaseRedCave1) &&
		uint8(wm.Location.MapNum) <= constants.MapNum(constants.MapSecretBaseShrub4)
}

func averageEVs(mon *entity.Pokemon) uint8 {
	if mon == nil {
		return 0
	}
	var total uint16
	for _, ev := range mon.Box.EVs {
		total += uint16(ev)
	}
	return uint8(total / 6)
}

// SetPlayerSecretBaseParty guarda la instantánea de equipo del jugador en Bases[0].Party
// (PBH: SetPlayerSecretBaseParty).
func (m *SecretBaseManager) SetPlayerSecretBaseParty(party []entity.Pokemon) {
	if m.Bases[0].SecretBaseID == 0 {
		return
	}
	p := &m.Bases[0].Party
	*p = SecretBaseParty{}
	partyID := 0
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		mon := &party[i]
		if mon.Box.Species == constants.SpeciesNone || mon.Box.IsEgg {
			continue
		}
		for mv := 0; mv < constants.MaxMonMoves; mv++ {
			p.Moves[partyID*constants.MaxMonMoves+mv] = mon.Box.Moves[mv]
		}
		p.Species[partyID] = mon.Box.Species
		p.HeldItems[partyID] = mon.Box.HeldItem
		p.Levels[partyID] = mon.Level
		p.Personality[partyID] = mon.Box.Personality
		p.EVs[partyID] = averageEVs(mon)
		partyID++
	}
}

// ClearPlayerSecretBase limpia Bases[0] preservando numSecretBasesReceived (PBH: ClearAndLeaveSecretBase / MoveOutOfSecretBase).
func (m *SecretBaseManager) ClearPlayerSecretBase(ws *state.WorldState, incrementStat bool) {
	if incrementStat && ws != nil {
		ws.IncrementGameStat(constants.GameStatMovedSecretBase)
	}
	received := m.Bases[0].NumSecretBasesReceived
	m.Bases[0] = SecretBase{
		NumSecretBasesReceived: received,
	}
}

// GetNumRegisteredSecretBases devuelve cuántas bases de amigos (1..19) están registradas (PBH: GetNumRegisteredSecretBases).
func (m *SecretBaseManager) GetNumRegisteredSecretBases() uint8 {
	var count uint8
	for i := 1; i < SecretBasesCount; i++ {
		if m.Bases[i].RegistryStatus != RegistryUnregistered {
			count++
		}
	}
	return count
}

// GetCurSecretBaseRegistrationValidity devuelve 0 si puede registrarse, 1 si ya está registrada y 2 si hay 10 registradas
// (PBH: GetCurSecretBaseRegistrationValidity).
func (m *SecretBaseManager) GetCurSecretBaseRegistrationValidity(ws *state.WorldState) uint16 {
	idx := 0
	if ws != nil {
		idx = int(ws.VarGet(constants.VarCurrentSecretBase))
	}
	if idx < 0 || idx >= SecretBasesCount {
		return 2
	}
	if m.Bases[idx].RegistryStatus != RegistryUnregistered {
		return 1
	}
	if m.GetNumRegisteredSecretBases() >= MaxRegisteredSecretBases {
		return 2
	}
	return 0
}

// ToggleCurSecretBaseRegistry alterna el registro de la base actual y activa FLAG_SECRET_BASE_REGISTRY_ENABLED
// (PBH: ToggleCurSecretBaseRegistry).
func (m *SecretBaseManager) ToggleCurSecretBaseRegistry(ws *state.WorldState) {
	if ws == nil {
		return
	}
	idx := int(ws.VarGet(constants.VarCurrentSecretBase))
	if idx < 0 || idx >= SecretBasesCount {
		return
	}
	m.Bases[idx].RegistryStatus ^= 1
	ws.FlagSet(constants.FlagSecretBaseRegistryEnabled)
}

// GetSecretBaseOwnerType calcula el arquetipo visual/diálogo (0..9) del propietario (PBH: GetSecretBaseOwnerType).
func (m *SecretBaseManager) GetSecretBaseOwnerType(idx int) uint8 {
	if idx < 0 || idx >= SecretBasesCount {
		return 0
	}
	return (m.Bases[idx].TrainerID[0] % 5) + uint8(m.Bases[idx].Gender)*5
}

// GetSecretBaseOwnerGfxID devuelve el sprite de entrenador para el propietario de la base idx.
func (m *SecretBaseManager) GetSecretBaseOwnerGfxID(idx int) constants.ObjEventGfx {
	return secretBaseOwnerGfxIDs[m.GetSecretBaseOwnerType(idx)%10]
}

// GetSecretBaseOwnerAndState reinicia el flag diario battledOwnerToday si corresponde y devuelve (ownerType, battledToday)
// (PBH: GetSecretBaseOwnerAndState).
func (m *SecretBaseManager) GetSecretBaseOwnerAndState(ws *state.WorldState) (uint8, bool) {
	idx := 0
	if ws != nil {
		idx = int(ws.VarGet(constants.VarCurrentSecretBase))
		if !ws.FlagGet(constants.FlagDailySecretBase) {
			for i := 0; i < SecretBasesCount; i++ {
				m.Bases[i].BattledOwnerToday = false
			}
			ws.FlagSet(constants.FlagDailySecretBase)
		}
	}
	if idx < 0 || idx >= SecretBasesCount {
		return 0, false
	}
	ownerType := m.GetSecretBaseOwnerType(idx)
	battled := m.Bases[idx].BattledOwnerToday
	if ws != nil {
		ws.SpecialVar0x8004 = uint16(ownerType)
		if battled {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	}
	return ownerType, battled
}

// InitSecretBaseVars reinicia los contadores y flags de TV al entrar a una Base Secreta (PBH: InitSecretBaseVars).
func (m *SecretBaseManager) InitSecretBaseVars(ws *state.WorldState) {
	if ws != nil {
		ws.VarSet(constants.VarSecretBaseStepCounter, 0)
		ws.VarSet(constants.VarSecretBaseLastItemUsed, 0)
		ws.VarSet(constants.VarSecretBaseLowTVFlags, 0)
		ws.VarSet(constants.VarSecretBaseHighTVFlags, 0)
		if ws.VarGet(constants.VarCurrentSecretBase) != 0 {
			ws.VarSet(constants.VarSecretBaseIsNotLocal, 1)
		} else {
			ws.VarSet(constants.VarSecretBaseIsNotLocal, 0)
		}
	}
	m.InFriendSecretBase = false
	m.StepCallbackState = 0
}

// CheckLeftFriendsSecretBase limpia las variables de visita cuando el jugador sale de la base de un amigo
// (PBH: CheckLeftFriendsSecretBase). Devuelve true si procede publicar el show de TV.
func (m *SecretBaseManager) CheckLeftFriendsSecretBase(wm *movement.WorldMovement, ws *state.WorldState) bool {
	if ws == nil {
		return false
	}
	if ws.VarGet(constants.VarSecretBaseIsNotLocal) != 0 && m.InFriendSecretBase && !CurMapIsSecretBase(wm) {
		m.InFriendSecretBase = false
		ws.VarSet(constants.VarSecretBaseStepCounter, 0)
		ws.VarSet(constants.VarSecretBaseLastItemUsed, 0)
		ws.VarSet(constants.VarSecretBaseLowTVFlags, 0)
		ws.VarSet(constants.VarSecretBaseHighTVFlags, 0)
		ws.VarSet(constants.VarSecretBaseIsNotLocal, 0)
		return true
	}
	return false
}

// SecretBasePerStepCallback implementa el callback por paso dentro de Bases Secretas
// (sillas, tiendas, tablas, tobogán, globos, bolas de barro, puertas rompibles, alfombras musicales/salto/giro)
// (PBH: SecretBasePerStepCallback).
func (m *SecretBaseManager) SecretBasePerStepCallback(wm *movement.WorldMovement, ws *state.WorldState) bool {
	if wm == nil || wm.MapView == nil || ws == nil {
		return false
	}
	if m.StepCallbackState == 0 {
		m.InFriendSecretBase = ws.VarGet(constants.VarCurrentSecretBase) != 0
		m.LastStepX, m.LastStepY = wm.PlayerGetDestCoords()
		m.StepCallbackState = 1
		return false
	}

	x, y := wm.PlayerGetDestCoords()
	if x == m.LastStepX && y == m.LastStepY {
		return false
	}
	m.LastStepX, m.LastStepY = x, y
	ws.VarSet(constants.VarSecretBaseStepCounter, ws.VarGet(constants.VarSecretBaseStepCounter)+1)

	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	tileID := constants.MetatileID(wm.MapView.GetMetatileIDAt(int(x), int(y)))

	addLow := func(flag constants.SecretBaseTVFlag) {
		if m.InFriendSecretBase {
			ws.VarSet(constants.VarSecretBaseLowTVFlags, ws.VarGet(constants.VarSecretBaseLowTVFlags)|uint16(flag))
		}
	}
	addHigh := func(flag constants.SecretBaseTVFlag) {
		if m.InFriendSecretBase {
			ws.VarSet(constants.VarSecretBaseHighTVFlags, ws.VarGet(constants.VarSecretBaseHighTVFlags)|uint16(flag))
		}
	}

	switch {
	case tileID == constants.MetatileSecretBaseSolidBoardTop || tileID == constants.MetatileSecretBaseSolidBoardBottom:
		addHigh(constants.SecretBaseUsedSolidBoard)
	case tileID == constants.MetatileSecretBaseSmallChair ||
		tileID == constants.MetatileSecretBasePokemonChair ||
		tileID == constants.MetatileSecretBaseHeavyChair ||
		tileID == constants.MetatileSecretBasePrettyChair ||
		tileID == constants.MetatileSecretBaseComfortChair ||
		tileID == constants.MetatileSecretBaseRaggedChair ||
		tileID == constants.MetatileSecretBaseBrickChair ||
		tileID == constants.MetatileSecretBaseCampChair ||
		tileID == constants.MetatileSecretBaseHardChair:
		addLow(constants.SecretBaseUsedChair)
	case tileID == constants.MetatileSecretBaseRedTentDoorTop ||
		tileID == constants.MetatileSecretBaseRedTentDoor ||
		tileID == constants.MetatileSecretBaseBlueTentDoorTop ||
		tileID == constants.MetatileSecretBaseBlueTentDoor:
		addLow(constants.SecretBaseUsedTent)
	case (mb == constants.MBImpassableNortheast && tileID == constants.MetatileSecretBaseStandCornerRight) ||
		(mb == constants.MBImpassableNorthwest && tileID == constants.MetatileSecretBaseStandCornerLeft):
		addHigh(constants.SecretBaseUsedStand)
	case mb == constants.MBImpassableWestAndEast && tileID == constants.MetatileSecretBaseSlideStairLanding:
		if m.InFriendSecretBase {
			v := ws.VarGet(constants.VarSecretBaseHighTVFlags)
			v ^= uint16(constants.SecretBaseUsedSlide)
			v |= uint16(constants.SecretBaseDeclinedSlide)
			ws.VarSet(constants.VarSecretBaseHighTVFlags, v)
		}
	case mb == constants.MBSlideSouth && tileID == constants.MetatileSecretBaseSlideSlideTop:
		if m.InFriendSecretBase {
			v := ws.VarGet(constants.VarSecretBaseHighTVFlags)
			v |= uint16(constants.SecretBaseUsedSlide)
			v ^= uint16(constants.SecretBaseDeclinedSlide)
			ws.VarSet(constants.VarSecretBaseHighTVFlags, v)
		}
	case mapgrid.MetatileBehaviorIsSecretBaseGlitterMat(mb):
		addHigh(constants.SecretBaseUsedGlitterMat)
	case mapgrid.MetatileBehaviorIsSecretBaseBalloon(mb):
		switch tileID {
		case constants.MetatileSecretBaseRedBalloon, constants.MetatileSecretBaseBlueBalloon, constants.MetatileSecretBaseYellowBalloon:
			addLow(constants.SecretBaseUsedBalloon)
		case constants.MetatileSecretBaseMudBall:
			addLow(constants.SecretBaseUsedMudBall)
		}
		wm.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileSecretBaseGround))
	case mapgrid.MetatileBehaviorIsSecretBaseBreakableDoor(mb):
		addHigh(constants.SecretBaseUsedBreakableDoor)
		wm.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileSecretBaseBreakableDoorBottomOpen))
		wm.MapView.SetMetatileIDAt(int(x), int(y-1), uint16(constants.MetatileSecretBaseBreakableDoorTopOpen))
	case mapgrid.MetatileBehaviorIsSecretBaseSoundMat(mb):
		addLow(constants.SecretBaseUsedNoteMat)
	case mapgrid.MetatileBehaviorIsSecretBaseJumpMat(mb):
		addHigh(constants.SecretBaseUsedJumpMat)
	case mapgrid.MetatileBehaviorIsSecretBaseSpinMat(mb):
		addHigh(constants.SecretBaseUsedSpinMat)
	}
	return false
}

// RegisterPerStepCallback registra SecretBasePerStepCallback en state.PerStepRegistry bajo StepCBSecretBase.
func (m *SecretBaseManager) RegisterPerStepCallback(reg *state.PerStepRegistry, wm *movement.WorldMovement, ws *state.WorldState) {
	if reg == nil {
		return
	}
	reg.Register(uint8(constants.StepCBSecretBase), func() bool {
		return m.SecretBasePerStepCallback(wm, ws)
	})
}

// Battle TV flag helpers (PBH: Declined/Won/Lost/DrewSecretBaseBattle).
func RecordSecretBaseBattleOutcome(ws *state.WorldState, lowFlag, highFlag constants.SecretBaseTVFlag) {
	if ws == nil || ws.VarGet(constants.VarCurrentSecretBase) == 0 {
		return
	}
	lowClear := uint16(constants.SecretBaseBattledWon | constants.SecretBaseBattledLost | constants.SecretBaseDeclinedBattle)
	low := ws.VarGet(constants.VarSecretBaseLowTVFlags) &^ lowClear
	high := ws.VarGet(constants.VarSecretBaseHighTVFlags) &^ uint16(constants.SecretBaseBattledDraw)
	if lowFlag != 0 {
		low |= uint16(lowFlag)
	}
	if highFlag != 0 {
		high |= uint16(highFlag)
	}
	ws.VarSet(constants.VarSecretBaseLowTVFlags, low)
	ws.VarSet(constants.VarSecretBaseHighTVFlags, high)
}

// =========================================================================
// Sincronización y deduplicación de Bases Secretas por Record Mixing
// PBH Ref: src/secret_base.c:1330-1770
// =========================================================================

func secretBasesBelongToSamePlayer(a, b *SecretBase) bool {
	return a.Gender == b.Gender && a.TrainerID == b.TrainerID && a.TrainerName == b.TrainerName
}

func (m *SecretBaseManager) secretBaseBelongsToPlayer(sb *SecretBase, profile state.PlayerProfilePort) bool {
	if sb.SecretBaseID == 0 || profile == nil {
		return false
	}
	if sb.Gender != profile.PlayerGender() || sb.TrainerName != profile.PlayerName() {
		return false
	}
	tid := profile.TrainerID()
	expected := [TrainerIDLength]uint8{uint8(tid), uint8(tid >> 8), uint8(tid >> 16), uint8(tid >> 24)}
	return sb.TrainerID == expected
}

func (m *SecretBaseManager) saveSecretBaseAt(idx int, sb *SecretBase, version constants.GameVersion, lang constants.Language, localLang constants.Language) {
	m.Bases[idx] = *sb
	m.Bases[idx].RegistryStatus = RegistryNew
	if version == constants.VersionSapphire || version == constants.VersionRuby {
		m.Bases[idx].Language = localLang
	}
	if version == constants.VersionEmerald && lang == constants.LanguageJapanese && len(m.Bases[idx].TrainerName) > 5 {
		m.Bases[idx].Language = localLang
	}
}

func (m *SecretBaseManager) getSecretBaseIndexFromID(id constants.SecretBaseID) int {
	for i := 0; i < SecretBasesCount; i++ {
		if m.Bases[i].SecretBaseID == id {
			return i
		}
	}
	return -1
}

func (m *SecretBaseManager) findAvailableSecretBaseIndex() int {
	for i := 1; i < SecretBasesCount; i++ {
		if m.Bases[i].SecretBaseID == 0 {
			return i
		}
	}
	return 0
}

func (m *SecretBaseManager) findUnregisteredSecretBaseIndex() int {
	for i := 1; i < SecretBasesCount; i++ {
		if m.Bases[i].RegistryStatus == RegistryUnregistered && !m.Bases[i].ToRegister {
			return i
		}
	}
	return 0
}

func (m *SecretBaseManager) trySaveFriendsSecretBase(sb *SecretBase, version constants.GameVersion, lang, localLang constants.Language) int {
	if sb.SecretBaseID == 0 {
		return 0
	}
	idx := m.getSecretBaseIndexFromID(sb.SecretBaseID)
	if idx == 0 {
		return 0
	}
	if idx != -1 {
		if m.Bases[idx].ToRegister {
			return 0
		}
		if m.Bases[idx].RegistryStatus != RegistryNew || sb.ToRegister {
			m.saveSecretBaseAt(idx, sb, version, lang, localLang)
			return idx
		}
		return 0
	}
	if free := m.findAvailableSecretBaseIndex(); free != 0 {
		m.saveSecretBaseAt(free, sb, version, lang, localLang)
		return free
	}
	if unreg := m.findUnregisteredSecretBaseIndex(); unreg != 0 {
		m.saveSecretBaseAt(unreg, sb, version, lang, localLang)
		return unreg
	}
	return 0
}

func clearDuplicateOwnedSecretBase(base *SecretBase, list *[SecretBasesCount]SecretBase, idx int) bool {
	for i := 0; i < SecretBasesCount; i++ {
		if list[i].SecretBaseID != 0 && secretBasesBelongToSamePlayer(base, &list[i]) {
			if idx == 0 || base.NumSecretBasesReceived > list[i].NumSecretBasesReceived {
				list[i] = SecretBase{}
				return false
			}
			list[i].ToRegister = base.ToRegister
			*base = SecretBase{}
			return true
		}
	}
	return false
}

func (m *SecretBaseManager) sortSecretBasesByRegistryStatus() {
	for i := 1; i < SecretBasesCount-1; i++ {
		for j := i + 1; j < SecretBasesCount; j++ {
			if (m.Bases[i].RegistryStatus == RegistryUnregistered && m.Bases[j].RegistryStatus == RegistryRegistered) ||
				(m.Bases[i].RegistryStatus == RegistryNew && m.Bases[j].RegistryStatus != RegistryNew) {
				m.Bases[i], m.Bases[j] = m.Bases[j], m.Bases[i]
			}
		}
	}
}

// ReceiveSecretBasesData fusiona y deduplica las Bases Secretas recibidas de 1 a 3 amigos durante
// Record Mixing respetando bases registradas y orden de prioridad (PBH: ReceiveSecretBasesData).
func (m *SecretBaseManager) ReceiveSecretBasesData(
	ws *state.WorldState,
	profile state.PlayerProfilePort,
	localLang constants.Language,
	friends [3]SecretBaseRecordMixer,
) {
	if ws != nil && !ws.FlagGet(constants.FlagReceivedSecretPower) {
		return
	}

	// 1. Eliminar primera copia antigua de la base del jugador en cada amigo
	var deletedMask uint8
	for i := 0; i < SecretBasesCount; i++ {
		for f := 0; f < 3; f++ {
			bit := uint8(1 << uint(f))
			if (deletedMask&bit) == 0 && m.secretBaseBelongsToPlayer(&friends[f].SecretBases[i], profile) {
				friends[f].SecretBases[i] = SecretBase{}
				deletedMask |= bit
			}
		}
		if deletedMask == 0x7 {
			break
		}
	}

	// 2. Deduplicar bases con mismo propietario preservando toRegister
	for i := 1; i < SecretBasesCount; i++ {
		if m.Bases[i].SecretBaseID != 0 {
			if m.Bases[i].RegistryStatus == RegistryRegistered {
				m.Bases[i].ToRegister = true
			}
			if !clearDuplicateOwnedSecretBase(&m.Bases[i], &friends[0].SecretBases, i) {
				if !clearDuplicateOwnedSecretBase(&m.Bases[i], &friends[1].SecretBases, i) {
					clearDuplicateOwnedSecretBase(&m.Bases[i], &friends[2].SecretBases, i)
				}
			}
		}
	}
	for i := 0; i < SecretBasesCount; i++ {
		if friends[0].SecretBases[i].SecretBaseID != 0 {
			friends[0].SecretBases[i].BattledOwnerToday = false
			if !clearDuplicateOwnedSecretBase(&friends[0].SecretBases[i], &friends[1].SecretBases, i) {
				clearDuplicateOwnedSecretBase(&friends[0].SecretBases[i], &friends[2].SecretBases, i)
			}
		}
	}
	for i := 0; i < SecretBasesCount; i++ {
		if friends[1].SecretBases[i].SecretBaseID != 0 {
			friends[1].SecretBases[i].BattledOwnerToday = false
			clearDuplicateOwnedSecretBase(&friends[1].SecretBases[i], &friends[2].SecretBases, i)
		}
		if friends[2].SecretBases[i].SecretBaseID != 0 {
			friends[2].SecretBases[i].BattledOwnerToday = false
		}
	}

	// 3. Guardar duplicados que estaban marcados toRegister
	for i := 0; i < SecretBasesCount; i++ {
		for f := 0; f < 3; f++ {
			if friends[f].SecretBases[i].ToRegister {
				m.trySaveFriendsSecretBase(&friends[f].SecretBases[i], friends[f].Version, friends[f].Language, localLang)
				friends[f].SecretBases[i] = SecretBase{}
			}
		}
	}

	// 4. Guardar las propias bases (slot 0) de los amigos
	for f := 0; f < 3; f++ {
		m.trySaveFriendsSecretBase(&friends[f].SecretBases[0], friends[f].Version, friends[f].Language, localLang)
	}

	// 5. Guardar bases registradas de amigos y luego no registradas
	for _, status := range [2]uint8{RegistryRegistered, RegistryUnregistered} {
		for f := 0; f < 3; f++ {
			for i := 1; i < SecretBasesCount; i++ {
				if friends[f].SecretBases[i].RegistryStatus == status {
					m.trySaveFriendsSecretBase(&friends[f].SecretBases[i], friends[f].Version, friends[f].Language, localLang)
				}
			}
		}
	}

	// 6. Restaurar toRegister -> Registered, ordenar y desmarcar New -> Unregistered
	for i := 1; i < SecretBasesCount; i++ {
		if m.Bases[i].ToRegister {
			m.Bases[i].RegistryStatus = RegistryRegistered
			m.Bases[i].ToRegister = false
		}
	}
	m.sortSecretBasesByRegistryStatus()
	for i := 1; i < SecretBasesCount; i++ {
		if m.Bases[i].RegistryStatus == RegistryNew {
			m.Bases[i].RegistryStatus = RegistryUnregistered
		}
	}
	if m.Bases[0].SecretBaseID != 0 && m.Bases[0].NumSecretBasesReceived != 0xFFFF {
		m.Bases[0].NumSecretBasesReceived++
	}
}

// ClearJapaneseSecretBases borra las Bases Secretas en idioma japonés (PBH: ClearJapaneseSecretBases).
func ClearJapaneseSecretBases(bases *[SecretBasesCount]SecretBase) {
	if bases == nil {
		return
	}
	for i := 0; i < SecretBasesCount; i++ {
		if bases[i].Language == constants.LanguageJapanese {
			bases[i] = SecretBase{}
		}
	}
}
